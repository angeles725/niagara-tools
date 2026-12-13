package com.x;

class MyModuleSpy extends Spy
{
  public void write(SpyWriter out) throws Exception
  {
    out.w("<a href=\"" + SpyWriter.addCsrfToken("gc") + "\">gc</a>");
  }
}
