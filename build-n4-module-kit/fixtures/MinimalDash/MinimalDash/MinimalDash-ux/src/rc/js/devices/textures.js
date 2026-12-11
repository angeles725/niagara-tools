/*
 * devices/textures.js — canvas textures for the device models. Without a DOM (node) every function returns null
 * and the models fall back to plain colours, so geometry and behaviour stay testable headless
 * (srcTest/rc/spec/MinimalDashDevicesSpec.js). Classic script + the DJS1 dual-export shim.
 */
var MinimalDashTextures = {
  hasDom: function () {
    return typeof document !== 'undefined';
  },

  /** A white printed tag with black text, or null without a DOM. THREE is passed in: the models never read a global. */
  label: function (THREE, text) {
    if (!MinimalDashTextures.hasDom()) { return null; }
    var c = document.createElement('canvas');
    c.width = 256;
    c.height = 64;
    var g = c.getContext('2d');
    g.fillStyle = '#f7f7f3';
    g.fillRect(0, 0, c.width, c.height);
    g.strokeStyle = '#222';
    g.lineWidth = 4;
    g.strokeRect(3, 3, c.width - 6, c.height - 6);
    g.fillStyle = '#111';
    g.font = 'bold 28px Arial, sans-serif';
    g.textAlign = 'center';
    g.textBaseline = 'middle';
    g.fillText(text, c.width / 2, c.height / 2, c.width - 24);
    return new THREE.CanvasTexture(c);
  }
};
if (typeof module !== 'undefined') { module.exports = MinimalDashTextures; }
