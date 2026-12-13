package com.x;

public class BOutModule extends BComponent
{
  // output-image-ok: the device starts at zero too and the first scan writes every channel before the first send
  private int[] a = new int[16];
  // output-image-ok:
  private int[] b = new int[16];

  public void started()
  {
    Clock.schedulePeriodically(this, BRelTime.makeSeconds(1), flush, null);
  }

  public void doFlush(Context cx)
  {
    link.write(a);
    link.write(b);
  }
}
