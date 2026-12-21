import { request } from '@/utils/http';

/**
 * 执行 ADB 指令
 * @param {Object} payload 命令参数 (target, op, proxyAddr, packageName, cmd)
 * @param {AbortSignal} signal
 */
export async function execAdbCommand(payload, signal) {
  const output = await request('/adb', {
    signal,
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });
  if (payload.op === 'listPackages') {
    if (!Array.isArray(output) || !output.every(pkg => typeof pkg === 'string')) {
      throw new Error('应用列表返回格式错误');
    }
  } else if (payload.op === 'getAppInfo') {
    if (!['versionName', 'versionCode', 'path'].every(key => typeof output?.[key] === 'string')) {
      throw new Error('应用信息返回格式错误');
    }
  } else if (typeof output !== 'string') {
    throw new Error('ADB 命令返回格式错误');
  }
  return output;
}

/**
 * 获取当前已连接的设备列表
 */
export async function fetchDevices() {
  const devices = await request('/devices');
  // Go 的 nil 切片会被编码为 null。
  if (devices === null) return [];
  if (!Array.isArray(devices) || !devices.every(device =>
    ['id', 'status', 'type'].every(key => typeof device?.[key] === 'string') &&
    (device.model === undefined || typeof device.model === 'string') &&
    (device.transportId === undefined || typeof device.transportId === 'string')
  )) throw new Error('设备列表返回格式错误');
  return devices;
}
