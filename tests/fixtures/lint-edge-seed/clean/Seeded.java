package com.x;
public class Seeded extends BComponent {
  public void started() { lastIn = getIn().getValue(); }
  public void changed(Property p, Context cx) {
    boolean in = getIn().getValue();
    if (in && !lastIn) { up(); }
    lastIn = in;
  }
  boolean lastIn;
}
class Steady extends BComponent {
  public void atSteadyState() { last = getIn().getValue(); }
  public void execute() { boolean in = getIn().getValue(); if (in && !last) { go(); } last = in; }
  boolean last;
}
class Desc extends BComponent {
  public void descendantsStarted() { this.last = getIn().getValue(); }
  public void onExecute() { boolean in = getIn().getValue(); if (in != last) { go(); } last = in; }
  boolean last;
}
class Numeric extends BComponent {
  public void changed(Property p, Context cx) { double v = getIn().getValue(); if (v != lastV) { go(); } lastV = v; }
  double lastV;
}
class Slot extends BComponent {
  public void changed(Property p, Context cx) { boolean in = getIn().getValue(); if (in && !getLastIn()) { up(); } setLastIn(in); }
}
class Const extends BComponent {
  public void changed(Property p, Context cx) { if (a && !flag) { go(); } }
  boolean flag;
}
class Other extends BComponent {
  public void started() { }
  public void doReset(Context cx) { boolean in = getIn().getValue(); if (in && !seen) { go(); } seen = in; }
  boolean seen;
}
// class Quoted extends BComponent { void changed() { if (in && !lastIn) { go(); } lastIn = in; } boolean lastIn; }
