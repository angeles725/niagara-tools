package com.x;

public class BComp extends BComponent
{
  @Override
  public void spy(SpyWriter out) throws Exception
  {
    super.spy(out);
    setFoo(3);
  }
}
