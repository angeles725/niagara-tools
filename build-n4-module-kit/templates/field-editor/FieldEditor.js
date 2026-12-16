define(['bajaux/Widget'], function (Widget) {
  'use strict';

  // A text input would silently remove CR and LF. Reject them before assigning value.
  function label(value) {
    if (typeof value !== 'string' || !value.trim() || /[\r\n]/.test(value)) {
      throw new TypeError('Expected a nonblank single-line string');
    }
    return value;
  }

  return class FieldEditor extends Widget {
    doInitialize(dom) {
      const root = dom[0];
      const input = root.ownerDocument.createElement('input');
      input.type = 'text';
      input.ariaLabel = 'Label';
      input.disabled = true;
      this.input = input;
      this.onInput = () => this.setModified(input.value !== this.baseline);
      input.addEventListener('input', this.onInput);
      root.appendChild(input);
    }

    doLoad(value) {
      this.baseline = label(value);
      this.input.value = this.baseline;
      this.input.disabled = false;
      this.setModified(false);
    }

    doRead() {
      return label(this.input.value);
    }

    doDestroy() {
      this.input.removeEventListener('input', this.onInput);
      this.input.remove();
      this.input = null;
      this.onInput = null;
      this.baseline = null;
    }
  };
});
