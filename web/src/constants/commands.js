/**
 * 预设常用 ADB 快捷命令配置
 */
export const COMMAND_OPTIONS = [
  { value: 'devices', label: '📱 adb devices (查看设备)' },
  { value: 'disconnect', label: '🔌 断开指定网络设备' },
  { value: 'logcat -t 200', label: 'Logcat 快照（最近 200 行）' },
  { value: 'shell pm list packages -3', label: '📦 第三方已安装应用列表' },
  { value: 'shell getprop ro.product.model', label: 'ℹ️ 获取设备型号' },
  { value: 'shell wm size', label: '📐 获取屏幕分辨率' },
  { value: 'shell dumpsys battery', label: '🔋 查看电池状态' },
  { value: 'shell ip route', label: '🌐 查看设备网络路由' }
];

/**
 * 默认设备表单初始数据模板
 */
export const DEFAULT_COMMAND_FORM = {
  ip: '',
  port: '5555',
  packageName: '',
  proxyAddr: ''
};

/**
 * 最大支持设备分组数
 */
export const MAX_GROUP_COUNT = 8;

export const OP_LABELS = {
  connect: '连接设备',
  disconnect: '断开设备',
  reconnect: '重连设备',
  getProxy: '读取代理',
  restoreProxy: '恢复原代理',
  setProxy: '设置代理',
  delProxy: '清除代理',
  listPackages: '读取已安装应用',
  getAppInfo: '获取应用信息',
  getPackage: '获取前台包名',
  start: '启动应用',
  restart: '重启应用',
  stop: '停止进程',
  clearCache: '清理缓存',
  clear: '清除应用数据'
};
