/**
 * The watch widget of ModuleA:ModuleADataPanel (registered by BModuleADataView): the panel's points, live.
 *
 * Three BajaScript calls, each adapted from the docDeveloper examples (examples/bajaScript):
 *   - panel.rpc('pointList') asks the station for the panel's validated point list (serverSideCall.js);
 *   - one baja.BatchResolve resolves every ORD in a single network call and subscribes them with one Subscriber
 *     (batchResolve.js, batching.js: one call for many points, not one call per point);
 *   - doDestroy unsubscribes every component and then detaches the handlers (subscription.js: unsubscribeAll(), detach()).
 *
 * The station enforces the signed-in user's permissions on every call; nothing here is a security check.
 *
 * @module nmodule/ModuleA/rc/js/ModuleAWatch
 */
define(['baja!', 'bajaux/Widget', 'underscore', 'nmodule/ModuleA/rc/js/watchShape'], function (baja, Widget, _, shape) {
  'use strict';

  /**
   * @class
   * @extends module:bajaux/Widget
   */
  return class ModuleAWatch extends Widget {
    constructor() {
      super(...arguments);
      // one Subscriber for the life of the widget: every component of the batch is subscribed through it
      this.$sub = new baja.Subscriber();
      this.$ords = [];
      this.$comps = [];
      this.$destroyed = false;
    }

    /** @param {JQuery} dom */
    doInitialize(dom) {
      this.$dom = dom;
      dom.html('<div class="moduleaWatch"><p class="moduleaMessage"></p><ul class="moduleaRows"></ul></div>');
      // arm the handler once; it only redraws (a subscriber callback is a regular function: `this` is the component that fired)
      this.$sub.attach('changed', () => this.$render());
    }

    /**
     * @param {baja.Component} panel an instance of ModuleA:ModuleADataPanel
     * @returns {Promise}
     */
    doLoad(panel) {
      return panel.rpc('pointList')
        .then((reply) => {
          if (this.$destroyed) { return null; }
          const ords = shape.pickOrds(reply);
          if (!ords.length) { return this.$message('no points: write slot ORDs into the panel\'s points slot'); }
          this.$message('');
          // one network call for all the ORDs; any ORD that does not resolve rejects the whole batch
          return new baja.BatchResolve(ords).resolve({ subscriber: this.$sub }).then((batch) => {
            // destroyed while resolving: release what was just subscribed
            if (this.$destroyed) { return this.$sub.unsubscribeAll(); }
            this.$ords = ords;
            this.$comps = batch.getTargetObjects();
            return this.$render();
          });
        })
        .catch((err) => this.$message(shape.describeError(err)));
    }

    /** Leaving the page releases the subscriptions: unsubscribeAll() is the network call, detach() only drops the handlers. */
    doDestroy() {
      this.$destroyed = true;
      const sub = this.$sub;
      return sub.unsubscribeAll().finally(() => sub.detach());
    }

    /** @private */
    $render() {
      const rows = this.$comps.map((comp, i) => shape.rowText(shape.labelOf(this.$ords[i]), this.$display(comp)));
      this.$dom.find('.moduleaRows').html(shape.rowsHtml(rows, _.escape));
    }

    /** @private */
    $display(comp) {
      return typeof comp.getOutDisplay === 'function' ? comp.getOutDisplay() : String(comp);
    }

    /** @private */
    $message(text) {
      this.$dom.find('.moduleaMessage').text(text);
    }
  };
});
