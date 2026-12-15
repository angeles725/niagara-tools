/*
 * watchShape.js — the pure half of the watch widget (no baja, no DOM): what the page accepts from the server's point list,
 * how a row reads, how rows become HTML. It loads as an AMD module in the station's page and with require() in node, where
 * srcTest/rc/watchShape.test.js runs it.
 */
(function () {
  'use strict';

  // The most points one watch holds: the same number as PanelPoints.MAX_POINTS in the -rt part. One batch resolve and one
  // Subscriber hold at most this many components.
  var MAX_ORDS = 50;
  // The longest ORD the page takes: PanelPoints.MAX_ORD_LENGTH in the -rt part.
  var MAX_ORD_LENGTH = 300;

  // The shape of an ORD the page resolves: <scheme>:|<scheme>:/<path>, one pipe and a path of names, so no BQL, no view and no
  // other pipeline. The server decides which ORDs are the panel's (PanelPoints.java); this only keeps a surprise out of the page.
  var ORD_SHAPE = /^[A-Za-z]+:\|[A-Za-z]+:\/[A-Za-z0-9_$.\-]+(\/[A-Za-z0-9_$.\-]+)*$/;

  /** The ORDs of the server's point-list reply, capped at MAX_ORDS; a reply of any other shape is an error. */
  function pickOrds(reply) {
    if (!reply || typeof reply !== 'object' || reply.ok !== true || !Array.isArray(reply.ords)) {
      throw new Error('unexpected reply from the server');
    }
    reply.ords.forEach(function (ord) {
      if (typeof ord !== 'string' || ord.length > MAX_ORD_LENGTH || !ORD_SHAPE.test(ord)) { throw new Error('unexpected reply from the server'); }
    });
    return reply.ords.slice(0, MAX_ORDS);
  }

  /** The last name of a slot ORD, with its $xx escapes undone ($20 is a space). */
  function labelOf(ord) {
    var last = String(ord).split('/').pop();
    return last.replace(/\$([0-9a-fA-F]{2})/g, function (m, hex) { return String.fromCharCode(parseInt(hex, 16)); });
  }

  function rowText(label, display) {
    return label + ': ' + display;
  }

  /** List items for the rows' texts; every text goes through escape, a function the caller passes (underscore's _.escape). */
  function rowsHtml(texts, escape) {
    return texts.map(function (t) { return '<li>' + escape(t) + '</li>'; }).join('');
  }

  /** One short line for any kind of failure (an Error, a string, an object with a message). */
  function describeError(err) {
    var text = err && typeof err === 'object' ? err.message : err;
    return typeof text === 'string' && text !== '' ? text.replace(/\s+/g, ' ').trim() : 'the call failed';
  }

  var api = { MAX_ORDS: MAX_ORDS, MAX_ORD_LENGTH: MAX_ORD_LENGTH, pickOrds: pickOrds, labelOf: labelOf, rowText: rowText, rowsHtml: rowsHtml, describeError: describeError };

  if (typeof define === 'function' && define.amd) {
    define([], function () { return api; });
  } else if (typeof module !== 'undefined' && module.exports) {
    module.exports = api;
  }
}());
