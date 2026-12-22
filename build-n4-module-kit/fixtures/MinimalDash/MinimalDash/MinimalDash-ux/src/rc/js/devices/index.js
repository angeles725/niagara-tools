/*
 * devices/index.js — the device models of the 3D view, one builder per id.
 *
 * Contract: every builder returns { id, kind, root, apply(state), update(dt, t) }. root is a THREE.Group in
 * metres, its origin the centre of the back face (the mounting surface) and the front = local +Z. apply(state)
 * sets the device from a reading (a status colour, a lit LED); update(dt, t) animates between readings. A model
 * is built from the THREE namespace passed in, never a global, and takes its textures from MinimalDashTextures
 * (null without a DOM), so a node spec builds it with a stub (srcTest/rc/spec/MinimalDashDevicesSpec.js).
 *
 * Every third-party device models a comment at its builder: source: (manual or datasheet, revision, figure
 * numbers), variant: (exactly as the source prints it, from the installed unit's nameplate, never the family
 * name) and, for a dimension the source does not give, "approximate" (types/dashboard.md § 3D device models).
 * Check one model alone, without a running station: open model.html?device=<id>.
 * Classic script + the DJS1 dual-export shim.
 */
var MinimalDashDevices = (function () {
  var Textures = typeof MinimalDashTextures !== 'undefined' ? MinimalDashTextures : require('./textures.js');

  /*
   * sample — a model to start from: replace it with the module's real devices, one builder each.
   * source: none (a placeholder box, not a real device)
   * variant: none
   * dimensions: approximate
   */
  var SAMPLE = { w: 0.3, h: 0.2, d: 0.1 };

  function buildSample(THREE) {
    var root = new THREE.Group();
    var body = new THREE.Mesh(new THREE.BoxGeometry(SAMPLE.w, SAMPLE.h, SAMPLE.d), new THREE.MeshStandardMaterial({ color: 0xc9ccd0 }));
    body.position.set(0, 0, SAMPLE.d / 2);
    root.add(body);
    var tag = new THREE.Mesh(new THREE.PlaneGeometry(0.16, 0.04), new THREE.MeshStandardMaterial({ color: 0xf7f7f3, map: Textures.label(THREE, 'SAMPLE') }));
    tag.position.set(0, -0.05, SAMPLE.d + 0.001);
    root.add(tag);
    var led = new THREE.Mesh(new THREE.SphereGeometry(0.01), new THREE.MeshStandardMaterial({ color: 0x777777 }));
    led.position.set(0.1, 0.06, SAMPLE.d + 0.01);
    root.add(led);
    return {
      id: 'sample',
      kind: 'sample',
      root: root,
      apply: function (state) {
        led.material.color.set(state && state.status === 'ok' ? 0x2fbf4a : 0xd93a2f);
      },
      update: function () {}
    };
  }

  var builders = { sample: buildSample };

  return {
    /** The ids model.html?device=<id> accepts. */
    ids: function () { return Object.keys(builders); },

    /** The device for an id, or null for an unknown one. */
    create: function (THREE, id) {
      return Object.prototype.hasOwnProperty.call(builders, id) ? builders[id](THREE) : null;
    }
  };
}());
if (typeof module !== 'undefined') { module.exports = MinimalDashDevices; }
