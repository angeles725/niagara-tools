/*
 * devices/model-view.js — model.html: one device from MinimalDashDevices on a neutral background, a front view and
 * a three-quarter view side by side. The device comes from ?device=<id> (the first id without one). Pure helpers
 * (param) are node-testable; run() needs the browser and the vendored THREE global.
 * Classic script + the DJS1 dual-export shim.
 */
var MinimalDashModelView = (function () {
  var BACKGROUND = 0xe6e8eb;
  var VIEWS = [
    { name: 'front', dir: [0, 0, 1] },
    { name: 'three-quarter', dir: [0.75, 0.5, 0.9] }
  ];

  /** The decoded value of query parameter <name> in a "?a=1&b=2" string, or null when absent. */
  function param(search, name) {
    var pairs = String(search || '').replace(/^\?/, '').split('&');
    for (var i = 0; i < pairs.length; i++) {
      var kv = pairs[i].split('=');
      if (kv[0] === name && kv.length > 1) { return decodeURIComponent(kv[1].replace(/\+/g, ' ')); }
    }
    return null;
  }

  function say(doc, text) {
    var p = doc.createElement('p');
    p.id = 'message';
    p.textContent = text;
    doc.body.appendChild(p);
    doc.documentElement.setAttribute('data-model-error', text);
  }

  /** Aim a camera at the device along dir, far enough that its bounding sphere fits the view. */
  function aim(THREE, camera, root, dir) {
    var box = new THREE.Box3().setFromObject(root);
    var centre = box.getCenter(new THREE.Vector3());
    var radius = Math.max(box.getSize(new THREE.Vector3()).length() / 2, 0.01);
    var distance = (radius / Math.sin((camera.fov * Math.PI) / 360)) * 1.1;
    camera.position.copy(centre).add(new THREE.Vector3(dir[0], dir[1], dir[2]).normalize().multiplyScalar(distance));
    camera.near = distance / 100;
    camera.far = distance * 10;
    camera.lookAt(centre);
    camera.updateProjectionMatrix();
  }

  /** Three.js r155 stopped multiplying light intensity by PI: scale it back so one value looks the same in both. */
  function lights(THREE, scene) {
    var k = parseInt(THREE.REVISION, 10) >= 155 ? Math.PI : 1;
    scene.add(new THREE.AmbientLight(0xffffff, 0.45 * k));
    var sun = new THREE.DirectionalLight(0xffffff, 0.5 * k);
    sun.position.set(1, 2, 3);
    scene.add(sun);
  }

  function draw(THREE, win, doc, device) {
    var w = win.innerWidth;
    var h = win.innerHeight;
    var renderer = new THREE.WebGLRenderer({ antialias: true });
    renderer.setPixelRatio(1);
    renderer.setSize(w, h);
    renderer.setClearColor(BACKGROUND);
    renderer.setScissorTest(true);
    doc.body.appendChild(renderer.domElement);
    var scene = new THREE.Scene();
    scene.add(device.root);
    lights(THREE, scene);
    VIEWS.forEach(function (view, i) {
      var camera = new THREE.PerspectiveCamera(35, w / 2 / h, 0.01, 100);
      aim(THREE, camera, device.root, view.dir);
      renderer.setViewport((i * w) / 2, 0, w / 2, h);
      renderer.setScissor((i * w) / 2, 0, w / 2, h);
      renderer.render(scene, camera);
    });
  }

  /** Build the device the URL names and draw both views; sets data-model-ready on <html> when done. */
  function run(win, doc) {
    var Devices = win.MinimalDashDevices;
    if (typeof win.THREE === 'undefined') { say(doc, 'three.js is not loaded: vendor build/three.min.js into rc/vendor/ (frontend-standard.md § Vendored libraries)'); return; }
    var id = param(win.location.search, 'device') || Devices.ids()[0];
    var device = Devices.create(win.THREE, id);
    if (!device) { say(doc, 'unknown device "' + id + '"; known: ' + Devices.ids().join(', ')); return; }
    device.apply({ status: 'ok' });
    device.update(0, 0);
    draw(win.THREE, win, doc, device);
    doc.documentElement.setAttribute('data-model-ready', device.id);
  }

  return { param: param, run: run, views: VIEWS };
}());
if (typeof module !== 'undefined') { module.exports = MinimalDashModelView; }
