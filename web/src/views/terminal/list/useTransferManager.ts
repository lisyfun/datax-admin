import { computed, reactive, ref } from 'vue';
import axios from 'axios';
import { toast } from 'vue-sonner';
import terminalApi from '@/api/terminal';

export type TransferDirection = 'upload' | 'download';
export type TransferStatus = 'running' | 'success' | 'error' | 'canceled';

export interface TransferTarget {
  id: number;
  name: string;
  host?: string;
}

export interface FloatingPosition {
  left: number;
  top: number;
}

type RestoreCallback = () => void;

export interface TransferTask {
  id: string;
  direction: TransferDirection;
  terminalId: number;
  terminalName: string;
  terminalHost?: string;
  fileName: string;
  remotePath: string;
  totalBytes: number;
  transferredBytes: number;
  progress: number;
  status: TransferStatus;
  message?: string;
  error?: string;
  createdAt: number;
  uploadId?: string;
  abortController?: AbortController;
  aborted?: boolean;
}

interface UploadChunkTask {
  index: number;
  offset: number;
  end: number;
  size: number;
}

const DEFAULT_UPLOAD_CHUNK_SIZE = 4 * 1024 * 1024;
const CHUNK_CONCURRENCY = 4;
const CHUNK_MAX_RETRIES = 2;
const CHUNK_RETRY_DELAYS_MS = [500, 1500] as const;

let taskCounter = 0;

// 模块级持久化状态，确保对话框关闭、最小化或切换菜单/服务器时后台传输与悬浮位置不断连
const tasks = ref<TransferTask[]>([]);
const panelExpanded = ref(false);
const minimizedUpload = ref(false);
const minimizedFileBrowser = ref(false);
const floatingPosition = ref<FloatingPosition | null>(null);
const uploadRestoreHandler = ref<RestoreCallback | null>(null);
const fileBrowserRestoreHandler = ref<RestoreCallback | null>(null);

export function formatFileSize(size: number): string {
  if (!Number.isFinite(size) || size <= 0) return '0 B';
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(2)} KB`;
  if (size < 1024 * 1024 * 1024) return `${(size / (1024 * 1024)).toFixed(2)} MB`;
  return `${(size / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

function extractApiError(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'response' in error) {
    const data = (error as { response?: { data?: { error?: string; message?: string } } }).response?.data;
    if (data?.error) return data.error;
    if (data?.message) return data.message;
  }
  return error instanceof Error && error.message ? error.message : fallback;
}

function isTransferCanceledError(error: unknown): boolean {
  if (axios.isCancel(error)) return true;
  if (error && typeof error === 'object') {
    const err = error as { code?: string; name?: string };
    if (err.code === 'ERR_CANCELED' || err.name === 'CanceledError' || err.name === 'AbortError') {
      return true;
    }
  }
  return false;
}

function isRetryableChunkError(error: unknown, signal: AbortSignal): boolean {
  if (signal.aborted || isTransferCanceledError(error)) {
    return false;
  }
  if (axios.isAxiosError(error)) {
    const status = error.response?.status;
    if (typeof status === 'number') {
      // 4xx 客户端/业务错误（400/401/403/404/409/413 等）不重试，仅 5xx 重试
      return status >= 500;
    }
    // 无 HTTP 响应：网络异常、超时等瞬态错误可重试
    return true;
  }
  return false;
}

function sleepWithSignal(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    if (signal.aborted) {
      reject(new axios.CanceledError('Transfer canceled'));
      return;
    }
    const onAbort = () => {
      window.clearTimeout(timer);
      reject(new axios.CanceledError('Transfer canceled'));
    };
    const timer = window.setTimeout(() => {
      signal.removeEventListener('abort', onAbort);
      resolve();
    }, ms);
    signal.addEventListener('abort', onAbort, { once: true });
  });
}

function joinRemotePath(dir: string, fileName: string): string {
  const cleaned = dir.trim() || '/tmp';
  if (cleaned === '/') return `/${fileName}`;
  return `${cleaned.replace(/\/+$/, '')}/${fileName}`;
}

function extractBaseName(remotePath: string): string {
  const normalized = remotePath.trim().replace(/\/+$/, '');
  const idx = normalized.lastIndexOf('/');
  return idx >= 0 ? normalized.slice(idx + 1) : normalized;
}

function sanitizeFilePrefix(name: string): string {
  return name.trim().replace(/[\\/:*?"<>|\s]+/g, '_') || 'server';
}

function createTaskId(direction: TransferDirection): string {
  taskCounter += 1;
  return `${direction}-${Date.now()}-${taskCounter}`;
}

function runChunkedUpload(task: TransferTask, file: File, targetDir: string, abortController: AbortController): void {
  const terminalId = task.terminalId;

  void (async () => {
    let firstFatalError: unknown = null;

    const cleanupRemoteUpload = () => {
      const cleanupId = task.uploadId;
      if (!cleanupId) return;
      task.uploadId = undefined;
      terminalApi.abortChunkUpload(terminalId, cleanupId).catch(() => {});
    };

    try {
      const initRes = await terminalApi.initChunkUpload(
        terminalId,
        {
          path: targetDir,
          filename: file.name,
          size: file.size,
          chunkSize: DEFAULT_UPLOAD_CHUNK_SIZE,
        },
        abortController.signal,
      );

      const uploadId = initRes.data.uploadId;
      task.uploadId = uploadId;
      if (initRes.data.remotePath) {
        task.remotePath = initRes.data.remotePath;
      }
      const chunkSize =
        initRes.data.chunkSize > 0 ? initRes.data.chunkSize : DEFAULT_UPLOAD_CHUNK_SIZE;

      if (task.aborted || abortController.signal.aborted) {
        throw new axios.CanceledError('Upload canceled');
      }

      if (file.size > 0) {
        const chunks: UploadChunkTask[] = [];
        for (let offset = 0, index = 0; offset < file.size; offset += chunkSize, index += 1) {
          const end = Math.min(offset + chunkSize, file.size);
          chunks.push({
            index,
            offset,
            end,
            size: end - offset,
          });
        }

        const completedChunkBytes = new Map<number, number>();
        const inFlightChunkBytes = new Map<number, number>();
        let maxReportedBytes = 0;

        const updateProgress = (allowBackward = false) => {
          if (task.aborted || task.status !== 'running') return;

          let completedSum = 0;
          completedChunkBytes.forEach((bytes) => {
            completedSum += bytes;
          });

          let inFlightSum = 0;
          inFlightChunkBytes.forEach((bytes) => {
            inFlightSum += bytes;
          });

          const rawTotal = Math.min(file.size, completedSum + inFlightSum);
          const totalLoaded = allowBackward ? rawTotal : Math.max(maxReportedBytes, rawTotal);
          maxReportedBytes = totalLoaded;

          task.transferredBytes = totalLoaded;
          task.progress = Math.min(99, Math.round((totalLoaded / file.size) * 100));
          task.message = `${formatFileSize(totalLoaded)} / ${formatFileSize(file.size)}`;
        };

        task.message = `0 B / ${formatFileSize(file.size)}`;

        const uploadChunkWithRetry = async (chunk: UploadChunkTask) => {
          const blob = file.slice(chunk.offset, chunk.end);
          let attempt = 0;

          while (true) {
            if (task.aborted || abortController.signal.aborted || firstFatalError) {
              throw new axios.CanceledError('Upload canceled');
            }

            try {
              await terminalApi.uploadFileChunk(
                terminalId,
                uploadId,
                chunk.offset,
                blob,
                {
                  signal: abortController.signal,
                  onUploadProgress: (ev) => {
                    if (task.aborted || task.status !== 'running' || firstFatalError) return;
                    const cap = Math.max(0, chunk.size - 1);
                    const evTotal = ev.total && ev.total > 0 ? ev.total : chunk.size;
                    const scaledLoaded =
                      evTotal === chunk.size
                        ? ev.loaded
                        : Math.floor((ev.loaded / evTotal) * chunk.size);
                    const clampedLoaded = Math.max(0, Math.min(cap, scaledLoaded));
                    const prevLoaded = inFlightChunkBytes.get(chunk.index) ?? 0;
                    if (clampedLoaded > prevLoaded) {
                      inFlightChunkBytes.set(chunk.index, clampedLoaded);
                      updateProgress(false);
                    }
                  },
                },
              );

              inFlightChunkBytes.delete(chunk.index);
              completedChunkBytes.set(chunk.index, chunk.size);
              updateProgress(false);
              return;
            } catch (error) {
              const canRetry =
                attempt < CHUNK_MAX_RETRIES &&
                !task.aborted &&
                !firstFatalError &&
                isRetryableChunkError(error, abortController.signal);

              if (!canRetry) {
                inFlightChunkBytes.delete(chunk.index);
                throw error;
              }

              const delayMs =
                CHUNK_RETRY_DELAYS_MS[attempt] ??
                CHUNK_RETRY_DELAYS_MS[CHUNK_RETRY_DELAYS_MS.length - 1];
              attempt += 1;
              inFlightChunkBytes.set(chunk.index, 0);
              updateProgress(true);
              await sleepWithSignal(delayMs, abortController.signal);
            }
          }
        };

        let nextChunkIdx = 0;
        const workerCount = Math.min(CHUNK_CONCURRENCY, chunks.length);
        const workers = Array.from({ length: workerCount }, async () => {
          while (true) {
            if (task.aborted || abortController.signal.aborted || firstFatalError) {
              return;
            }
            const idx = nextChunkIdx;
            if (idx >= chunks.length) {
              return;
            }
            nextChunkIdx += 1;

            try {
              await uploadChunkWithRetry(chunks[idx]);
            } catch (error) {
              if (!task.aborted && !isTransferCanceledError(error)) {
                if (!firstFatalError) {
                  firstFatalError = error;
                }
                abortController.abort();
                cleanupRemoteUpload();
              }
              return;
            }
          }
        });

        await Promise.all(workers);

        if (firstFatalError) {
          throw firstFatalError;
        }
      }

      if (task.aborted || abortController.signal.aborted) {
        throw new axios.CanceledError('Upload canceled');
      }

      task.message = '正在完成远程文件写入...';
      await terminalApi.completeChunkUpload(terminalId, uploadId, abortController.signal);

      if (task.aborted || abortController.signal.aborted) {
        throw new axios.CanceledError('Upload canceled');
      }

      task.transferredBytes = file.size;
      task.progress = 100;
      task.status = 'success';
      task.message = formatFileSize(file.size);
      task.error = undefined;
      task.uploadId = undefined;
      task.abortController = undefined;
      toast.success(`${task.terminalName}: ${file.name} 上传成功`);
    } catch (error) {
      cleanupRemoteUpload();
      task.abortController = undefined;

      const isCanceled =
        task.aborted ||
        (!firstFatalError && (abortController.signal.aborted || isTransferCanceledError(error)));

      if (isCanceled) {
        task.status = 'canceled';
        task.message = '已取消';
        task.error = undefined;
        return;
      }

      const errMsg = extractApiError(error, '上传失败');
      task.status = 'error';
      task.error = errMsg;
      task.message = undefined;
      if (!axios.isAxiosError(error)) {
        toast.error(`${task.terminalName}: ${errMsg}`);
      }
    }
  })();
}

function runFileDownload(
  task: TransferTask,
  downloadAsName: string,
  abortController: AbortController,
): void {
  void (async () => {
    try {
      const response = await terminalApi.downloadFile(
        task.terminalId,
        task.remotePath,
        (ev) => {
          if (task.aborted || task.status !== 'running') return;
          const total = ev.total && ev.total > 0 ? ev.total : task.totalBytes;
          if (total > 0) {
            task.totalBytes = total;
            task.transferredBytes = Math.min(total, ev.loaded);
            task.progress = Math.min(99, Math.round((ev.loaded / total) * 100));
            task.message = `${formatFileSize(task.transferredBytes)} / ${formatFileSize(total)}`;
          } else if (ev.loaded > 0) {
            task.transferredBytes = ev.loaded;
            task.message = `已接收 ${formatFileSize(ev.loaded)}`;
          }
        },
        abortController.signal,
      );

      if (task.aborted || abortController.signal.aborted) {
        throw new axios.CanceledError('Download canceled');
      }

      const contentType = String(response.headers?.['content-type'] || '').toLowerCase();
      const blob =
        response.data instanceof Blob
          ? response.data
          : new Blob([response.data], { type: 'application/octet-stream' });

      // 防御非二进制错误响应（如代理/后端返回 JSON 或 HTML 页面）
      if (contentType.includes('application/json') || contentType.includes('text/html')) {
        let errMsg = '下载失败，服务器返回了非文件响应';
        if (contentType.includes('application/json')) {
          try {
            const parsed = JSON.parse(await blob.text());
            errMsg = parsed?.error || parsed?.message || errMsg;
          } catch {
            // 忽略解析错误
          }
        }
        task.status = 'error';
        task.error = errMsg;
        task.message = undefined;
        task.abortController = undefined;
        toast.error(`${task.terminalName}: ${errMsg}`);
        return;
      }

      const downloadUrl = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = downloadUrl;
      link.download = downloadAsName;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.setTimeout(() => {
        window.URL.revokeObjectURL(downloadUrl);
      }, 1000);

      const finalSize = blob.size || task.totalBytes || task.transferredBytes;
      task.totalBytes = finalSize;
      task.transferredBytes = finalSize;
      task.progress = 100;
      task.status = 'success';
      task.message = formatFileSize(finalSize);
      task.error = undefined;
      task.abortController = undefined;
      toast.success(`${task.terminalName}: ${task.fileName} 下载成功`);
    } catch (error) {
      task.abortController = undefined;
      const isCanceled =
        task.aborted || abortController.signal.aborted || isTransferCanceledError(error);

      if (isCanceled) {
        task.status = 'canceled';
        task.message = '已取消';
        task.error = undefined;
        return;
      }

      const errMsg = extractApiError(error, '下载失败');
      task.status = 'error';
      task.error = errMsg;
      task.message = undefined;
      if (!axios.isAxiosError(error)) {
        toast.error(`${task.terminalName}: ${errMsg}`);
      }
    }
  })();
}

export function useTransferManager() {
  const activeTasks = computed(() => tasks.value.filter((t) => t.status === 'running'));
  const activeCount = computed(() => activeTasks.value.length);
  const activeUploadCount = computed(
    () => activeTasks.value.filter((t) => t.direction === 'upload').length,
  );
  const activeDownloadCount = computed(
    () => activeTasks.value.filter((t) => t.direction === 'download').length,
  );
  const finishedCount = computed(() => tasks.value.filter((t) => t.status !== 'running').length);

  const overallProgress = computed(() => {
    const running = activeTasks.value;
    if (running.length === 0) return 0;

    let knownTotal = 0;
    let knownTransferred = 0;
    for (const task of running) {
      if (task.totalBytes > 0) {
        knownTotal += task.totalBytes;
        knownTransferred += Math.min(task.totalBytes, task.transferredBytes);
      }
    }

    if (knownTotal > 0) {
      return Math.min(99, Math.round((knownTransferred / knownTotal) * 100));
    }

    const avg = running.reduce((sum, task) => sum + task.progress, 0) / running.length;
    return Math.min(99, Math.round(avg));
  });

  const canRestoreUpload = computed(
    () => minimizedUpload.value && Boolean(uploadRestoreHandler.value),
  );
  const canRestoreFileBrowser = computed(
    () => minimizedFileBrowser.value && Boolean(fileBrowserRestoreHandler.value),
  );

  const shouldShowFloating = computed(
    () => tasks.value.length > 0 || canRestoreUpload.value || canRestoreFileBrowser.value,
  );

  const startUpload = (targets: TransferTarget[], files: File[], remoteDir: string): TransferTask[] => {
    const targetDir = remoteDir.trim() || '/tmp';
    const created: TransferTask[] = [];

    for (const file of files) {
      for (const target of targets) {
        const abortController = new AbortController();
        const task = reactive<TransferTask>({
          id: createTaskId('upload'),
          direction: 'upload',
          terminalId: target.id,
          terminalName: target.name || `终端${target.id}`,
          terminalHost: target.host,
          fileName: file.name,
          remotePath: joinRemotePath(targetDir, file.name),
          totalBytes: file.size,
          transferredBytes: 0,
          progress: 0,
          status: 'running',
          message: '正在初始化上传...',
          createdAt: Date.now(),
          abortController,
          aborted: false,
        });

        tasks.value.unshift(task);
        created.push(task);
        runChunkedUpload(task, file, targetDir, abortController);
      }
    }

    return created;
  };

  const getActiveDownloadTask = (terminalId: number, remotePath: string): TransferTask | undefined => {
    return tasks.value.find(
      (t) =>
        t.direction === 'download' &&
        t.status === 'running' &&
        t.terminalId === terminalId &&
        t.remotePath === remotePath,
    );
  };

  const startDownload = (
    target: TransferTarget,
    remotePath: string,
    options?: { fileName?: string; fileSize?: number; downloadAsName?: string; silentStartToast?: boolean },
  ): TransferTask => {
    const normalizedPath = remotePath.trim();
    const existing = getActiveDownloadTask(target.id, normalizedPath);
    if (existing) {
      return existing;
    }

    const fileName = options?.fileName || extractBaseName(normalizedPath) || 'download';
    const downloadAsName = options?.downloadAsName || fileName;
    const abortController = new AbortController();

    const task = reactive<TransferTask>({
      id: createTaskId('download'),
      direction: 'download',
      terminalId: target.id,
      terminalName: target.name || `终端${target.id}`,
      terminalHost: target.host,
      fileName,
      remotePath: normalizedPath,
      totalBytes: options?.fileSize || 0,
      transferredBytes: 0,
      progress: 0,
      status: 'running',
      message: '正在连接下载...',
      createdAt: Date.now(),
      abortController,
      aborted: false,
    });

    tasks.value.unshift(task);
    if (!options?.silentStartToast) {
      toast.info(`${task.terminalName}: 开始下载 ${fileName}`);
    }
    runFileDownload(task, downloadAsName, abortController);
    return task;
  };

  const startBatchDownload = (targets: TransferTarget[], remotePath: string): TransferTask[] => {
    const normalizedPath = remotePath.trim();
    const baseFileName = extractBaseName(normalizedPath) || 'download';
    const multiServer = targets.length > 1;

    const created = targets.map((target) =>
      startDownload(target, normalizedPath, {
        fileName: baseFileName,
        downloadAsName: multiServer
          ? `${sanitizeFilePrefix(target.name)}-${baseFileName}`
          : baseFileName,
        silentStartToast: true,
      }),
    );

    if (created.length > 0) {
      toast.info(`已开始从 ${created.length} 台服务器并发下载 ${baseFileName}`);
      panelExpanded.value = true;
    }
    return created;
  };

  const cancelTask = (taskId: string) => {
    const task = tasks.value.find((t) => t.id === taskId);
    if (!task || task.status !== 'running' || task.aborted) return;

    task.aborted = true;
    task.status = 'canceled';
    task.message = '已取消';
    task.error = undefined;
    task.abortController?.abort();
    task.abortController = undefined;

    if (task.direction === 'upload' && task.uploadId) {
      const cleanupId = task.uploadId;
      task.uploadId = undefined;
      terminalApi.abortChunkUpload(task.terminalId, cleanupId).catch(() => {});
    }
  };

  const cancelAllActive = () => {
    activeTasks.value.forEach((task) => cancelTask(task.id));
  };

  const removeTask = (taskId: string) => {
    const idx = tasks.value.findIndex((t) => t.id === taskId);
    if (idx !== -1 && tasks.value[idx].status !== 'running') {
      tasks.value.splice(idx, 1);
    }
  };

  const clearFinished = () => {
    tasks.value = tasks.value.filter((t) => t.status === 'running');
  };

  const setMinimizedUpload = (val: boolean) => {
    minimizedUpload.value = val;
  };

  const setMinimizedFileBrowser = (val: boolean) => {
    minimizedFileBrowser.value = val;
  };

  const setFloatingPosition = (pos: FloatingPosition | null) => {
    floatingPosition.value = pos;
  };

  const registerRestoreHandlers = (handlers: {
    onRestoreUpload?: RestoreCallback;
    onRestoreFileBrowser?: RestoreCallback;
  }) => {
    if (handlers.onRestoreUpload) {
      uploadRestoreHandler.value = handlers.onRestoreUpload;
    }
    if (handlers.onRestoreFileBrowser) {
      fileBrowserRestoreHandler.value = handlers.onRestoreFileBrowser;
    }

    return () => {
      if (handlers.onRestoreUpload && uploadRestoreHandler.value === handlers.onRestoreUpload) {
        uploadRestoreHandler.value = null;
      }
      if (
        handlers.onRestoreFileBrowser &&
        fileBrowserRestoreHandler.value === handlers.onRestoreFileBrowser
      ) {
        fileBrowserRestoreHandler.value = null;
      }
    };
  };

  const restoreUpload = () => {
    uploadRestoreHandler.value?.();
  };

  const restoreFileBrowser = () => {
    fileBrowserRestoreHandler.value?.();
  };

  return {
    tasks,
    panelExpanded,
    minimizedUpload,
    minimizedFileBrowser,
    floatingPosition,
    canRestoreUpload,
    canRestoreFileBrowser,
    activeTasks,
    activeCount,
    activeUploadCount,
    activeDownloadCount,
    finishedCount,
    overallProgress,
    shouldShowFloating,
    startUpload,
    startDownload,
    startBatchDownload,
    getActiveDownloadTask,
    cancelTask,
    cancelAllActive,
    removeTask,
    clearFinished,
    setMinimizedUpload,
    setMinimizedFileBrowser,
    setFloatingPosition,
    registerRestoreHandlers,
    restoreUpload,
    restoreFileBrowser,
    formatFileSize,
  };
}
