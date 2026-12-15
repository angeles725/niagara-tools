/*
 * rpcClient.js — the browser side of ModuleAEndpoint: an AMD module for a page or a bajaux widget of this station.
 *
 *   require(['nmodule/ModuleA/rc/js/rpcClient'], function (client) {
 *     client.readPoints('station:|slot:/Services/ModuleAEndpoint', ['Plant/Fan1', 'Plant/Fan2']).then(function (rows) { ... });
 *   });
 *
 * baja.rpc(ord, methodName, args...) rides BOX (sys/rpc) and answers a Promise (the ok/fail callbacks are deprecated).
 * The station checks the caller's permissions on every call; nothing here is a security check, it only keeps a call
 * well formed and small.
 */
define(['baja!', 'nmodule/ModuleA/rc/js/rpcShape'], function (baja, shape) {
  'use strict';

  /**
   * Read many points: one call per MAX_PATHS paths, not one per point.
   * @param {string} endpointOrd the ORD of the BModuleAEndpoint component
   * @param {string[]} paths paths below the endpoint's scope
   * @returns {Promise.<Object>} path -> { ok: true, value } or { ok: false, error }
   */
  function readPoints(endpointOrd, paths) {
    var calls = shape.chunks(paths).map(function (chunk) {
      return baja.rpc(endpointOrd, 'readPoints', chunk);
    });
    return Promise.all(calls).then(shape.mergeReads);
  }

  /**
   * Write one number to an operator slot as the signed-in user; the promise rejects when the station refuses.
   * @returns {Promise.<Object>} { ok: true, path, slot, value }
   */
  function writePoint(endpointOrd, path, slot, value) {
    return new Promise(function (resolve) { resolve(shape.writeBody(path, slot, value)); })
      .then(function (body) { return baja.rpc(endpointOrd, 'writePoint', body); });
  }

  return { readPoints: readPoints, writePoint: writePoint, describeError: shape.describeError };
});
