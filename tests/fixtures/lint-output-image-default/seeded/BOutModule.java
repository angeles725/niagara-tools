package com.x;

public class BOutModule extends BComponent
{
  private int[] image = new int[16];

  public void started()
  {
    image = link.readAll();
    Clock.schedulePeriodically(this, BRelTime.makeSeconds(1), flush, null);
  }

  public void doFlush(Context cx)
  {
    link.write(image);
  }
}
