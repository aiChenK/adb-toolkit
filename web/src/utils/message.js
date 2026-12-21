import { reactive } from 'vue';

export const notices = reactive([]);
let nextId = 0;

function show(type, text) {
  notices.push({ id: ++nextId, type, text });
  setTimeout(() => notices.shift(), 3000);
}

export const message = {
  success: text => show('success', text),
  error: text => show('error', text),
  warning: text => show('warning', text),
  info: text => show('info', text)
};
