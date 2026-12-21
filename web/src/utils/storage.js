import { DEFAULT_COMMAND_FORM, MAX_GROUP_COUNT } from '@/constants/commands';
import { message } from '@/utils/message';

export const STORAGE_KEY_DEVICE_GROUPS = 'adb_toolkit_device_groups';

export function newDeviceGroup(title) {
  return {
    id: crypto.getRandomValues(new Uint32Array(2)).join('-'),
    title,
    commandForm: { ...DEFAULT_COMMAND_FORM }
  };
}

/**
 * 从 localStorage 读取已保存的设备分组配置
 * @returns {Array|null} 格式化后的设备组列表，读取失败或无数据时返回 null
 */
export function loadStoredDeviceGroups() {
  try {
    const rawData = localStorage.getItem(STORAGE_KEY_DEVICE_GROUPS);
    if (!rawData) {
      return null;
    }
    const parsed = JSON.parse(rawData);
    if (!Array.isArray(parsed) || parsed.length === 0) {
      return null;
    }

    // 限制最大分组数并规范化字段
    const ids = new Set();
    const validItems = parsed.slice(0, MAX_GROUP_COUNT).map((item, index) => {
      const itemTitle = item && typeof item.title === 'string' && item.title.trim()
        ? item.title.trim()
        : `设备 ${index + 1}`;
      const itemForm = item && typeof item.commandForm === 'object' && item.commandForm !== null
        ? item.commandForm
        : {};

      const group = newDeviceGroup(itemTitle);
      if (typeof item?.id === 'string' && item.id && !ids.has(item.id)) group.id = item.id;
      ids.add(group.id);
      for (const key of Object.keys(group.commandForm)) {
        if (typeof itemForm[key] === 'string') group.commandForm[key] = itemForm[key];
      }
      return group;
    });

    return validItems.length > 0 ? validItems : null;
  } catch (err) {
    console.warn('[Storage] 读取设备分组缓存失败:', err);
    return null;
  }
}

/**
 * 将设备分组配置写入 localStorage
 * @param {Array} items 设备分组列表
 */
export function saveStoredDeviceGroups(items) {
  try {
    if (!Array.isArray(items)) {
      return;
    }
    const cleanItems = items.map(item => ({
      id: item.id,
      title: item.title,
      commandForm: item.commandForm
    }));
    localStorage.setItem(STORAGE_KEY_DEVICE_GROUPS, JSON.stringify(cleanItems));
  } catch (err) {
    console.warn('[Storage] 保存设备分组缓存失败:', err);
  }
}

/**
 * 清除设备分组的 localStorage 缓存
 */
export function clearStoredDeviceGroups() {
  try {
    localStorage.removeItem(STORAGE_KEY_DEVICE_GROUPS);
  } catch (err) {
    console.warn('[Storage] 清除设备分组缓存失败:', err);
  }
}

export function readPreference(key) {
  try {
    return localStorage.getItem(key);
  } catch (error) {
    message.warning('无法读取本地偏好设置：' + error.message);
    return null;
  }
}

export function savePreference(key, value) {
  try {
    localStorage.setItem(key, value);
  } catch (error) {
    message.warning('无法保存本地偏好设置：' + error.message);
  }
}

export function readList(key) {
  const saved = readPreference(key);
  if (!saved) return [];
  try {
    const values = JSON.parse(saved);
    if (Array.isArray(values) && values.every(value => typeof value === 'string')) return values;
    console.warn('本地记录格式无效', key);
  } catch (error) {
    console.warn('无法解析本地记录', key, error);
  }
  return [];
}

const proxyKey = 'adb_toolkit_original_proxy:';

export function loadOriginalProxies() {
  const proxies = new Map();
  try {
    for (let i = 0; i < sessionStorage.length; i++) {
      const key = sessionStorage.key(i);
      if (key.startsWith(proxyKey)) proxies.set(key.slice(proxyKey.length), sessionStorage.getItem(key));
    }
  } catch (error) {
    message.warning('无法读取原代理记录：' + error.message);
  }
  return proxies;
}

export function saveOriginalProxy(target, value) {
  if (value === undefined) sessionStorage.removeItem(proxyKey + target);
  else sessionStorage.setItem(proxyKey + target, value);
}
