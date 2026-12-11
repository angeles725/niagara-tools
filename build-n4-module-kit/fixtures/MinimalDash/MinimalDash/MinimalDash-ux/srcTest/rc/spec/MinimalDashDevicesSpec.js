/*
 * MinimalDashDevicesSpec.js — the 3D device models stay node-testable (types/dashboard.md § 3D device models).
 *
 * Every id MinimalDashDevices lists builds a device of the contract { id, kind, root, apply, update } with a THREE
 * stub (no WebGL, no DOM); an unknown id builds nothing; a texture is null without a DOM; the model page reads
 * ?device=<id>. Offline: node srcTest/rc/spec/MinimalDashDevicesSpec.js (exit 0 pass, 1 a problem). Not a
 * Jasmine/Karma spec: the spec aggregator does not list it.
 */
var path = require('path');
var rc = path.join(__dirname, '..', '..', '..', 'src', 'rc', 'js', 'devices');
var Devices = require(path.join(rc, 'index.js'));
var Textures = require(path.join(rc, 'textures.js'));
var View = require(path.join(rc, 'model-view.js'));
var problems = [];

function check(ok, what) { if (!ok) { problems.push(what); } }

/** The few THREE classes the models use, as bare records: enough to build a device, nothing to render. */
function stubThree() {
  var T = {};
  function vec() { return { x: 0, y: 0, z: 0, set: function (x, y, z) { this.x = x; this.y = y; this.z = z; return this; } }; }
  T.Group = function () { this.children = []; this.position = vec(); this.rotation = vec(); this.add = function (c) { this.children.push(c); return this; }; };
  T.Mesh = function (g, m) { this.geometry = g; this.material = m; this.position = vec(); this.rotation = vec(); };
  T.BoxGeometry = function (w, h, d) { this.size = [w, h, d]; };
  T.SphereGeometry = function (r) { this.radius = r; };
  T.PlaneGeometry = function (w, h) { this.size = [w, h]; };
  T.MeshStandardMaterial = function (p) { this.params = p || {}; this.color = { set: function () {} }; };
  return T;
}

var THREE = stubThree();
check(Devices.ids().length >= 1, 'index.js lists no device id');
Devices.ids().forEach(function (id) {
  var d = Devices.create(THREE, id);
  check(!!d, id + ': create returned nothing');
  if (!d) { return; }
  check(d.id === id, id + ': device.id is ' + d.id);
  check(typeof d.kind === 'string' && d.kind !== '', id + ': no kind');
  check(!!d.root && Array.isArray(d.root.children) && d.root.children.length > 0, id + ': root holds no part');
  check(typeof d.apply === 'function', id + ': no apply(state)');
  check(typeof d.update === 'function', id + ': no update(dt, t)');
  if (typeof d.apply === 'function') { d.apply({ status: 'ok' }); d.apply({ status: 'alarm' }); }
  if (typeof d.update === 'function') { d.update(0.016, 1); }
});
check(Devices.create(THREE, 'no-such-device') === null, 'an unknown id must build nothing');
check(Textures.label(THREE, 'x') === null, 'a texture is not null without a DOM');
check(View.param('?device=sample', 'device') === 'sample', 'param: ?device=sample');
check(View.param('?a=1&device=x%20y&b=2', 'device') === 'x y', 'param: decoded, among others');
check(View.param('', 'device') === null && View.param('?a=1', 'device') === null, 'param: absent is null');

if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('devices: ' + Devices.ids().length + ' device(s) OK');
