// dashboard-login-reset.js <login.js> <protocol>: runs the template's login.js against a fake document with the
// forced-change form, types a matching password, submits, and prints {"disabled":b,"submitted":n,"notices":n}.
const fs = require('fs');
const src = fs.readFileSync(process.argv[2], 'utf8');
const protocol = process.argv[3];
const byId = {};
const mk = (id) => ({
  id, value: '', disabled: false, className: '', textContent: '', attrs: {}, listeners: {}, children: [], submitted: 0,
  addEventListener(t, f) { this.listeners[t] = f; },
  getAttribute(n) { return n in this.attrs ? this.attrs[n] : null; },
  setAttribute(n, v) { this.attrs[n] = v; },
  appendChild(c) { this.children.push(c); },
  set innerHTML(v) { this.children = []; },
  submit() { this.submitted++; },
  parentNode: { notices: 0, insertBefore() { this.notices++; } },
});
['reset-form', 'new-password', 'confirm-password', 'rules', 'login-submit', 'resetToken'].forEach((id) => { byId[id] = mk(id); });
byId['reset-form'].attrs['data-rules'] = '{}';
const doc = { getElementById: (id) => byId[id] || null, createElement: () => mk('x') };
const win = {
  location: { protocol },
  sjcl: { codec: { base64: { fromBits: (b) => b }, utf8String: { toBits: (s) => s } } },
};
new Function('window', 'document', src.replace(/\}\)\(window, document\);\s*$/, '})(window, document);'))(win, doc);
byId['new-password'].value = 'abc';
byId['confirm-password'].value = 'abc';
byId['new-password'].listeners.input();
byId['reset-form'].listeners.submit({ preventDefault() {} });
console.log(JSON.stringify({
  disabled: byId['login-submit'].disabled, submitted: byId['reset-form'].submitted,
  notices: byId['reset-form'].parentNode.notices,
}));
