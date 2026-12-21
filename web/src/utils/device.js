export function usesPort(ip) {
  const host = ip.trim();
  return host === 'localhost' || /^\d{1,3}(\.\d{1,3}){3}$/.test(host);
}

export function deviceAddress({ ip, port }) {
  const host = ip.trim();
  return usesPort(host) ? `${host}:${port.trim() || '5555'}` : host;
}

export function isWirelessTarget(target) {
  if (/\._adb-tls-connect\._tcp\.?$/.test(target)) return true;
  const match = target.match(/^(?:[^\s:]+|\[[^\]]+\]):(\d+)$/);
  return !!match && Number(match[1]) > 0 && Number(match[1]) <= 65535;
}

export function connectionType(device) {
  if (device.id.startsWith('emulator-')) return '模拟器';
  return device.type === 'tcpip' ? '无线' : 'USB';
}

export function statusHint(device) {
  if (!device || device.status === 'device') return '';
  if (device.status === 'unauthorized') return '未授权，请解锁设备并允许调试，再刷新设备';
  if (device.status === 'offline') {
    return isWirelessTarget(device.id) ? '离线，请重连' : '离线，请重新连接设备后刷新';
  }
  return '设备不可用（' + device.status + '）';
}

// 仅用于执行状态和日志，目标冲突和实际参数仍由 core/command.go 处理。
export function runningTarget(target, cmd = '', devices = []) {
  if (!cmd) return target;
  const tokens = cmd.trim().matchAll(/(?:[^ \t"']|"[^"]*"?|'[^']*'?)+/g);
  const next = () => tokens.next().value?.[0].replace(/"([^"]*)"?|'([^']*)'?/g, '$1$2');
  let option = next();
  if (option === 'adb') option = next();
  let selector = '';

  // 遇到子命令即停止，避免把 shell pm list packages -s 当成设备选择。
  while (option?.startsWith('-')) {
    if (option === '-s') {
      const serial = next();
      target ||= serial || '';
    } else if (/^-s\d/.test(option)) target ||= option.slice(2);
    else if (['-H', '-P', '-L'].includes(option)) {
      next();
      devices = [];
    } else if (option === '--one-device') next();
    else if (option === '-t') selector = '-t ' + next();
    else if (option === '-d' || option === '-e' || /^-t\d/.test(option)) selector = option;
    option = next();
  }
  if (option?.startsWith('wait-for-')) option = next();
  if (['devices', 'version', 'help', 'start-server', 'kill-server', 'server-status', 'mdns', 'host-features'].includes(option)) {
    return '全局';
  }
  if (['connect', 'disconnect', 'pair'].includes(option)) {
    const address = next();
    if (address) return deviceAddress({ ip: address, port: '' });
    return option === 'disconnect' ? target : '';
  }
  if (target) return target;
  if (selector.startsWith('-t')) {
    const id = selector.slice(2).trim();
    return devices.find(device => device.transportId === id)?.id || selector;
  }
  if (selector) {
    const matches = devices.filter(device => (connectionType(device) === 'USB') === (selector === '-d'));
    return matches.length === 1 ? matches[0].id : selector;
  }
  return devices.length === 1 ? devices[0].id : '';
}
