package com.x;

public class BMyNetwork extends BDeviceNetwork
{
  @Override
  public void started() throws Exception {
    super.started();
    Spy.ROOT.add("myMod", new MyModuleSpy(this));  // key = module short name
  }

  @Override
  public void stopped() throws Exception {
    Spy.ROOT.remove("myMod");
    super.stopped();
  }
}
