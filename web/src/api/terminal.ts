import type { AxiosProgressEvent } from 'axios';
import request from '@/utils/request';
import type {
  TerminalInfo,
  CreateTerminalData,
  UpdateTerminalData,
  TerminalListParams,
  TerminalListResponse,
} from '@/types/terminal';

// 文件信息类型
export interface FileInfo {
  name: string;
  path: string;
  size: number;
  mode: number;
  modTime: string;
  isDir: boolean;
  children?: FileInfo[];
}

export interface InitChunkUploadRequest {
  path: string;
  filename: string;
  size: number;
  chunkSize?: number;
}

export interface InitChunkUploadResponse {
  uploadId: string;
  chunkSize: number;
  remotePath: string;
}

export interface UploadChunkOptions {
  signal?: AbortSignal;
  onUploadProgress?: (event: AxiosProgressEvent) => void;
}

export interface UploadChunkResponse {
  uploadId: string;
  written: number;
  totalSize: number;
}

export interface CompleteChunkUploadResponse {
  message: string;
  remotePath: string;
  size: number;
  duration: string;
}

export default {
  // 创建终端
  createTerminal(data: CreateTerminalData) {
    return request.post<{ message: string }>('/terminals', data);
  },

  // 更新终端
  updateTerminal(id: number, data: UpdateTerminalData) {
    return request.put<{ message: string }>(`/terminals/${id}`, data);
  },

  // 删除终端
  deleteTerminal(id: number) {
    return request.delete<{ message: string }>(`/terminals/${id}`);
  },

  // 获取终端列表
  getTerminalList(params: TerminalListParams) {
    return request.get<TerminalListResponse>('/terminals', { params });
  },

  // 获取终端详情
  getTerminalById(id: number) {
    return request.get<TerminalInfo>(`/terminals/${id}`);
  },

  // 更新终端状态
  updateTerminalStatus(id: number, status: 'online' | 'offline') {
    return request.put<{ message: string }>(`/terminals/${id}/status`, { status });
  },

  // 连接终端
  connectTerminal(id: number) {
    return request.post<{ message: string }>(`/terminals/${id}/connect`);
  },

  // 断开终端连接
  disconnectTerminal(id: number) {
    return request.post<{ message: string }>(`/terminals/${id}/disconnect`);
  },

  // 上传文件到终端
  uploadFiles(
    id: number,
    data: FormData,
    onUploadProgress?: (event: AxiosProgressEvent) => void,
  ) {
    return request.post<{ message: string }>(`/terminals/${id}/upload`, data, {
      timeout: 30 * 60 * 1000, // 30分钟超时
      maxContentLength: Infinity, // 不限制响应大小
      maxBodyLength: Infinity, // 不限制请求大小
      onUploadProgress,
    });
  },

  // 初始化分片上传
  initChunkUpload(
    id: number,
    data: InitChunkUploadRequest,
    signal?: AbortSignal,
  ) {
    return request.post<InitChunkUploadResponse>(
      `/terminals/${id}/upload/init`,
      {
        chunkSize: 4 * 1024 * 1024,
        ...data,
      },
      {
        signal,
      },
    );
  },

  // 上传单个分片（原始二进制流直传）
  uploadFileChunk(
    id: number,
    uploadId: string,
    offset: number,
    chunk: Blob,
    options?: UploadChunkOptions,
  ) {
    return request.post<UploadChunkResponse>(
      `/terminals/${id}/upload/chunk`,
      chunk,
      {
        params: { uploadId, offset },
        headers: {
          'Content-Type': 'application/octet-stream',
        },
        timeout: 5 * 60 * 1000, // 单个 4MB 分片 5 分钟超时
        maxContentLength: Infinity,
        maxBodyLength: Infinity,
        signal: options?.signal,
        onUploadProgress: options?.onUploadProgress,
      },
    );
  },

  // 完成分片上传
  completeChunkUpload(
    id: number,
    uploadId: string,
    signal?: AbortSignal,
  ) {
    return request.post<CompleteChunkUploadResponse>(
      `/terminals/${id}/upload/complete`,
      { uploadId },
      {
        timeout: 5 * 60 * 1000,
        signal,
      },
    );
  },

  // 取消并清理分片上传
  abortChunkUpload(id: number, uploadId: string) {
    return request.delete<{ message: string }>(
      `/terminals/${id}/upload/${encodeURIComponent(uploadId)}`,
    );
  },

  // 从终端下载文件
  downloadFile(
    id: number,
    path: string,
    onDownloadProgress?: (event: AxiosProgressEvent) => void,
    signal?: AbortSignal,
  ) {
    return request.get<Blob>(`/terminals/${id}/download`, {
      params: { path },
      responseType: 'blob',
      timeout: 10 * 60 * 1000, // 10分钟超时
      headers: {
        Accept: 'application/octet-stream',
      },
      signal,
      onDownloadProgress,
    });
  },

  // 获取终端文件列表
  getFileList(id: number, path: string = '.', page: number = 1, pageSize: number = 100) {
    return request.get<{
      data: FileInfo[],
      currentPath?: string,
      total: number,
      page: number,
      pageSize: number,
      hasMore: boolean
    }>(`/terminals/${id}/files`, {
      params: { path, page, pageSize },
    });
  },
};
