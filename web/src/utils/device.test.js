import assert from 'node:assert/strict';
import test from 'node:test';
import { deviceAddress, runningTarget } from './device.js';

test('手写 -s、下拉目标和设备组按同一序列号识别执行状态', () => {
  const group = deviceAddress({ ip: '192.168.1.10', port: '5555' });
  const cmd = 'adb -H localhost -P 5037 -s "192.168.1.10:5555" shell id';
  assert.equal(runningTarget('', cmd), group);
  assert.equal(runningTarget(group, 'shell id'), group);
  assert.equal(runningTarget('', 'adb -s A shell id'), 'A');
  assert.equal(runningTarget('', '-s\tB shell id'), 'B');
  assert.equal(runningTarget('', '-s1234 shell id'), '1234');
  assert.equal(runningTarget('', 'shell pm list packages -s android'), '');
  assert.equal(runningTarget('', 'adb shell "echo -s B"'), '');
  assert.equal(runningTarget('A', 'adb -s B shell id'), 'A');

  const devices = [{ id: 'A', type: 'usb', transportId: '1' }, { id: group, type: 'tcpip', transportId: '2' }];
  assert.equal(runningTarget('A', 'adb devices -l', devices), '全局');
  assert.equal(runningTarget('', 'adb disconnect 192.168.1.10', devices), group);
  assert.equal(runningTarget('', 'adb -t 2 logcat -t 200', devices), group);
  assert.equal(runningTarget('', 'adb -d shell id', devices), 'A');
  assert.equal(runningTarget('', 'logcat -t 200', devices), '');
  assert.equal(runningTarget('', 'logcat -t 200', devices.slice(0, 1)), 'A');
});
