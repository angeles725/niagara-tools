package com.x;

public class BOutModule extends BComponent
{
  private int[] image = new int[16];
  private boolean[] written = new boolean[16];

  public void setChannel(int ch, int v) { image[ch] = v; written[ch] = true; }

  public void started()
  {
    Clock.schedulePeriodically(this, BRelTime.makeSeconds(1), flush, null);
  }

  public void doFlush(Context cx)
  {
    for (int i = 0; i < image.length; i++)
    {
      if (written[i]) link.write(i, image[i]);
    }
  }
}
