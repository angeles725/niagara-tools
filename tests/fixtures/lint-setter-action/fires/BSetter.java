package com.x;

@NiagaraType
@NiagaraAction(name = "setThreshold", parameterType = "BDouble", flags = Flags.OPERATOR)
public class BSetter extends BComponent
{
  public void doSetThreshold(BDouble v, Context cx)
  {
    setThresholdValue(v.getDouble());
  }
  public void changed(Property p, Context cx)
  {
    super.changed(p, cx);
    if (p == go && getGo())
    {
      doIt();
      setGo(false);
    }
  }
}
