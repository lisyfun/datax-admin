import axios from 'axios';
import type { InternalAxiosRequestConfig, AxiosResponse } from 'axios';
import { toast } from 'vue-sonner';
import router from '@/router';
import { useUserStore } from '@/stores/user';
import { usePermissionStore } from '@/stores/permission';
import { useMenuStore } from '@/stores/menu';
import { encryptData, decryptData, isEncryptionEnabled, type EncryptedResponse } from '@/utils/crypto';

let isHandlingUnauthorized = false;

function handleUnauthorized(): void {
  if (isHandlingUnauthorized) return;
  isHandlingUnauthorized = true;

  try {
    useUserStore().logout();
    usePermissionStore().resetPermissions();
    useMenuStore().resetMenuState();
  } catch {
    // Pinia 尚未初始化时忽略
  }

  const releaseGuard = () => {
    window.setTimeout(() => {
      isHandlingUnauthorized = false;
    }, 500);
  };

  const currentRoute = router.currentRoute.value;
  if (currentRoute.path !== '/login') {
    toast.error('登录已过期，请重新登录');
    const query =
      currentRoute.fullPath && currentRoute.fullPath !== '/login'
        ? { redirect: currentRoute.fullPath }
        : undefined;
    router
      .push({ path: '/login', query })
      .catch(() => {})
      .finally(releaseGuard);
  } else {
    releaseGuard();
  }
}

// 创建 axios 实例
const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  timeout: 600000,
  headers: {
    'Content-Type': 'application/json',
  },
  // 添加 withCredentials 配置，使请求带上 cookie
  withCredentials: true,
});

// 后端错误响应可能是 { error: "..." }，也可能是 { code, message: "..." }，
// 统一提取可展示的文案。
function extractErrorMessage(data: any, fallback: string): string {
  if (data && typeof data === 'object') {
    return data.error || data.message || fallback;
  }
  return fallback;
}

// 如果响应被加密，尝试解密（成功/失败响应都需要处理）
function maybeDecryptResponse(response: AxiosResponse | undefined): void {
  if (!response) return;
  if (response.headers?.['content-encryption'] !== 'true' || !isEncryptionEnabled()) {
    return;
  }
  try {
    const encryptedResponse = response.data as EncryptedResponse;
    if (encryptedResponse?.data && encryptedResponse?.signature && encryptedResponse?.timestamp) {
      response.data = decryptData(encryptedResponse);
    }
  } catch (error) {
    // 解密失败时保留原始数据
  }
}

// 请求拦截器
request.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const isBinaryRequest =
      config.data instanceof Blob ||
      config.data instanceof ArrayBuffer ||
      ArrayBuffer.isView(config.data);

    // FormData 上传时移除默认 application/json，让浏览器自动附带 multipart boundary
    if (config.data instanceof FormData && config.headers) {
      if (typeof config.headers.delete === 'function') {
        config.headers.delete('Content-Type');
      } else {
        delete config.headers['Content-Type'];
      }
    } else if (isBinaryRequest && config.headers) {
      // 原始二进制请求体（如分片上传 Blob/ArrayBuffer）保留 application/octet-stream，不被默认 application/json 覆盖
      const currentContentType =
        typeof config.headers.get === 'function'
          ? config.headers.get('Content-Type')
          : config.headers['Content-Type'];
      if (!currentContentType || String(currentContentType).toLowerCase().startsWith('application/json')) {
        if (typeof config.headers.set === 'function') {
          config.headers.set('Content-Type', 'application/octet-stream');
        } else {
          config.headers['Content-Type'] = 'application/octet-stream';
        }
      }
    }

    const isBinaryResponse =
      config.responseType === 'blob' || config.responseType === 'arraybuffer';

    // 如果启用了加密
    if (isEncryptionEnabled()) {
      config.headers = config.headers || {};
      // 二进制下载响应不启用应用层加密，避免破坏文件流
      if (!isBinaryResponse) {
        config.headers['Accept-Encryption'] = 'true';
      }

      // 如果有请求数据且是POST/PUT/PATCH方法，则加密请求数据
      if (config.data && (config.method === 'post' || config.method === 'put' || config.method === 'patch')) {
        try {
          // FormData 和原始二进制请求体（分片上传等场景）不需要加密
          if (!(config.data instanceof FormData) && !isBinaryRequest) {
            // 加密请求数据
            config.data = encryptData(config.data);
          }
        } catch (error) {
          // 如果加密失败，继续使用原始数据
        }
      }
    }

    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse) => {
    maybeDecryptResponse(response);
    return response;
  },
  (error) => {
    // 主动取消的请求（如 AbortController）静默透传，避免误报网络错误
    if (
      axios.isCancel(error) ||
      error?.code === 'ERR_CANCELED' ||
      error?.name === 'CanceledError' ||
      error?.name === 'AbortError'
    ) {
      return Promise.reject(error);
    }

    if (error.response) {
      // 错误响应也可能被应用层加密，先尝试解密再取文案
      maybeDecryptResponse(error.response);

      // 如果是 blob / arraybuffer 类型的错误响应，解析后端返回的 JSON 错误信息
      const responseType = error.response.config?.responseType;
      if (responseType === 'blob' && error.response.data instanceof Blob) {
        return error.response.data.text().then(
          (text: string) => {
            try {
              const errorData = JSON.parse(text);
              error.response.data = errorData;
              if (error.response.status === 401) {
                handleUnauthorized();
              } else {
                toast.error(extractErrorMessage(errorData, '下载失败'));
              }
            } catch {
              if (error.response.status === 401) {
                handleUnauthorized();
              } else {
                toast.error('下载失败');
              }
            }
            return Promise.reject(error);
          },
          () => {
            if (error.response.status === 401) {
              handleUnauthorized();
            } else {
              toast.error('下载失败');
            }
            return Promise.reject(error);
          },
        );
      }

      if (responseType === 'arraybuffer' && error.response.data instanceof ArrayBuffer) {
        try {
          const text = new TextDecoder('utf-8').decode(error.response.data);
          error.response.data = JSON.parse(text);
        } catch {
          // 非 JSON 错误体，回退到状态码默认提示
        }
      }

      const { status } = error.response;
      const message = extractErrorMessage(error.response.data, '');
      switch (status) {
        case 401:
          handleUnauthorized();
          break;
        case 403:
          toast.error(message || '没有权限访问');
          break;
        case 404:
          toast.error(message || '请求的资源不存在');
          break;
        case 500:
          toast.error(message || '服务器错误');
          break;
        default:
          toast.error(message || '请求失败');
      }
    } else {
      toast.error('网络错误，请检查网络连接');
    }
    return Promise.reject(error);
  }
);

export default request;
