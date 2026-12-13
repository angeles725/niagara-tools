package com.x;

@NiagaraType
@NiagaraAction(name = "reset", flags = Flags.OPERATOR | Flags.CONFIRM_REQUIRED)
public class BClean extends BComponent
{
  public void doReset(Context cx)
  {
    setTrips(0);
    setHours(0);
  }
  public void changed(Property p, Context cx)
  {
    super.changed(p, cx);
    if (p == go && getGo())
    {
      doIt();
      setDone(true);
    }
  }
}
