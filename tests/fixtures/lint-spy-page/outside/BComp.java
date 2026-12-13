package com.x;

public class BComp extends BComponent
{
  @Override
  public void spy(SpyWriter out) throws Exception
  {
    super.spy(out);
    out.prop("Foo", getFoo());
  }

  public void refresh()
  {
    setFoo(3);
  }
}
