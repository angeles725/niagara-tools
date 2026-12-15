/*
 * rpcShape.js — the pure half of the RPC caller (no baja, no DOM): how a long list is cut into calls, how the replies
 * merge, what a write may carry. It loads as an AMD module in the station's page and with require() in node, where
 * srcTest/rc/rpcShape.test.js runs it.
 */
(function () {
  'use strict';

  // The most paths one readPoints call takes: the same number as RpcPayload.MAX_PATHS in the -rt part (src/com/example/ModuleA/model/RpcPayload.java). A longer list is
  // several calls, so one call never asks the station for unbounded work.
  var MAX_PATHS = 50;

  /** Cut a list into arrays of at most size (default MAX_PATHS) entries, in order. */
  function chunks(paths, size) {
    if (!Array.isArray(paths)) { throw new Error('chunks needs an array of paths'); }
    var n = size === undefined ? MAX_PATHS : size;
    if (typeof n !== 'number' || !(n >= 1) || n > MAX_PATHS || n % 1 !== 0) {
      throw new Error('chunk size must be a whole number from 1 to ' + MAX_PATHS);
    }
    var out = [];
    for (var i = 0; i < paths.length; i += n) { out.push(paths.slice(i, i + n)); }
    return out;
  }

  /** Merge the replies of several readPoints calls into one object: path -> { ok, value } or { ok:false, error }. */
  function mergeReads(replies) {
    var rows = {};
    replies.forEach(function (reply) {
      if (!reply || typeof reply.points !== 'object' || reply.points === null) { throw new Error('unexpected reply from the endpoint'); }
      Object.keys(reply.points).forEach(function (p) { rows[p] = reply.points[p]; });
    });
    return rows;
  }

  /** The body of a writePoint call; refuses here what the endpoint would refuse, so a bad value never leaves the page. */
  function writeBody(path, slot, value) {
    if (typeof path !== 'string' || path === '' || typeof slot !== 'string' || slot === '') {
      throw new Error('a write needs a path and a slot');
    }
    if (typeof value !== 'number' || !isFinite(value)) { throw new Error('a write needs a finite number'); }
    return { path: path, slot: slot, value: value };
  }

  /** One short line for any kind of failure (an Error, a string, an object with a message). */
  function describeError(err) {
    var text = err && typeof err === 'object' ? err.message : err;
    return typeof text === 'string' && text !== '' ? text.replace(/\s+/g, ' ').trim() : 'the call failed';
  }

  var api = { MAX_PATHS: MAX_PATHS, chunks: chunks, mergeReads: mergeReads, writeBody: writeBody, describeError: describeError };

  if (typeof define === 'function' && define.amd) {
    define([], function () { return api; });
  } else if (typeof module !== 'undefined' && module.exports) {
    module.exports = api;
  }
}());
