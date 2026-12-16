define(['baja!', 'bajaux/Widget'], function (baja, Widget) {
  'use strict';

  return class VisibleWidget extends Widget {
    doInitialize(dom) {
      dom.html('<output></output><label>Local note <input></label>');
      this.$retired = [];
      this.$live = dom.find('output');
      this.$note = dom.find('input');
      this.$editCount = 0;
      this.$note.on('input', () => {
        this.$editCount++;
        this.setModified(true);
      });
    }

    async doLoad(model) {
      if (this.$disposed) return;
      const key = JSON.stringify(model.ords);
      if (key !== this.$ordKey) {
        if (this.isModified()) throw new Error('Unsaved note: save before changing points');
        this.$stop();
        this.$ordKey = key;
      }
      this.$model = model;
      if (!this.isModified()) this.$note.val(model.note);
      return this.$start();
    }

    doChanged() {
      if (this.$points) this.$live.text(this.$points.map(p => p.getOutDisplay()).join(', '));
    }

    doRead() {
      return this.$note.val();
    }

    doSave(validValue) {
      return this.$model.save(validValue);
    }

    async saveNote() {
      if (!this.isModified()) return;
      const edits = this.$editCount;
      await this.save(); // Widget validates, calls doSave, then clears modified.
      if (!this.$disposed && this.$editCount !== edits) this.setModified(true);
    }

    setHostVisible(visible) {
      this.$hostVisible = visible;
      return visible ? this.$start() : this.$stop();
    }

    async $start() {
      const generation = this.$generation;
      await this.$cleanup();
      if (generation !== this.$generation) return;
      if (!this.$hostVisible || !this.$model || this.$disposed) return;
      if (!this.$sub) {
        this.$sub = new baja.Subscriber();
        this.$batchReady = this.$resolve(this.$sub);
      }
      return this.$batchReady;
    }

    async $resolve(sub) {
      try {
        const batch = await new baja.BatchResolve(this.$model.ords).resolve({ subscriber: sub });
        if (sub === this.$sub) {
          this.$points = batch.getTargetObjects();
          sub.attach('changed', () => {
            if (sub === this.$sub) this.doChanged();
          });
          this.doChanged();
          return;
        }
      } catch (error) {
        if (sub === this.$sub) {
          await this.$stop();
          throw error;
        }
      }
      // A retired batch can acquire subscriptions even after the first cleanup.
      await this.$cleanup(sub);
    }

    $stop() {
      this.$generation = {}; // Invalidate reveals still waiting on an earlier cleanup.
      const sub = this.$sub;
      if (sub) {
        this.$sub = this.$points = null;
        this.$live.text('');
        sub.detach();
      }
      return this.$cleanup(sub);
    }

    $cleanup(sub) {
      if (sub) this.$retired.push(sub);
      if (this.$closing) return this.$closing;
      this.$closing = Promise.resolve().then(async () => {
        const failed = new Map();
        while (this.$retired.length) {
          const owner = this.$retired.shift();
          if (failed.has(owner)) continue; // Retry only on a later explicit call.
          try {
            await owner.unsubscribeAll();
          } catch (error) {
            failed.set(owner, error);
          }
        }
        this.$retired = Array.from(failed.keys());
        this.$closing = null;
        if (failed.size) throw failed.values().next().value;
      });
      return this.$closing;
    }

    doDestroy() {
      this.$disposed = true;
      return this.$stop();
    }
  };
});
