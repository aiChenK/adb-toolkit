export async function request(url, options = {}) {
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (options.signal?.aborted) abort();
  options.signal?.addEventListener('abort', abort);
  const timer = setTimeout(abort, 25000);
  let response;
  try {
    response = await fetch(url, { ...options, signal: controller.signal });
    const result = await response.json();

    if (!response.ok || result?.success === false) {
      const error = new Error(result?.errMessage || result?.error || `请求 ${url} 失败 (HTTP ${response.status})`);
      if (response.status === 504) error.name = 'TimeoutError';
      throw error;
    }
    if (result?.success !== true || !('data' in result)) {
      throw new Error(`接口 ${url} 返回格式错误`);
    }
    return result.data;
  } catch (error) {
    if (error.name === 'AbortError') {
      if (options.signal?.aborted) throw new Error('已取消请求，设备端结果未知');
      const detail = url === '/adb' ? '，设备端结果未知' : '';
      throw new DOMException(`请求 ${url} 超时（25 秒）${detail}`, 'TimeoutError');
    }
    if (error instanceof SyntaxError) {
      throw new Error(`接口 ${url} 未返回有效 JSON (HTTP ${response.status})`);
    }
    throw error;
  } finally {
    clearTimeout(timer);
    options.signal?.removeEventListener('abort', abort);
  }
}
