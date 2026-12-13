package com.x;

public class BOutModule extends BComponent
{
  private int[] image = new int[16];

  public void doSendNow(Context cx)
  {
    link.write(image);
  }
}
