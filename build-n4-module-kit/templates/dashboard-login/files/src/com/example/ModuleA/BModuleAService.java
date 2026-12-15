/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import com.example.ModuleA.login.LoginActivator;
import com.example.ModuleA.login.model.LoginActivation;
import com.example.ModuleA.setup.AutoSetupActivator;
import java.util.logging.Logger;
import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Action;
import javax.baja.sys.BAbstractService;
import javax.baja.sys.BRelTime;
import javax.baja.sys.BStation;
import javax.baja.sys.Clock;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

/**
 * BModuleAService — the module's service (drop it under the station's Services). At station start it makes the
 * module's login template the station's login page (the rule is LoginActivation: only when
 * WebService.loginTemplate is empty, the stock one or a retired type of this module; never over another custom
 * template) and saves the station. Put the dashboard's other station-wide behaviour here too.
 *
 * <p>Also when {@code autoSetup} is true, it adds what the dashboard needs and the station lacks and never
 * changes what exists (AutoSetupActivator): a wire-sheet position for the components below it, the alarm classes
 * under the AlarmService and the ux servlet next to it. That work is not done in {@code stationStarted()}, which
 * holds the start sequence: it is scheduled once ({@code Clock.schedule}, {@link #SETUP_DELAY_MS} later) on the
 * hidden {@code runAutoSetup} action, so a large station finishes starting first (types/actions.md § 2, the
 * engine thread; devguide execution: keep started() short). One station save follows, shared with the login's
 * (a pending save is replaced, never doubled).</p>
 *
 * <p>Rollback: set {@code applyLogin} false AND clear Services/WebService.loginTemplate (the slot stays set
 * otherwise); then remove the module only after the slot no longer names its type (a station whose slot names a
 * missing type answers HTTP 500 on /login). [ev: types/dashboard.md § The module ships its own login]</p>
 */
@NiagaraType
// Login activation: at station start the service sets WebService.loginTemplate to this module's login template
// when it is empty, the stock one or a retired type of this module. False turns that off; it never changes a
// template that is already set.
@NiagaraProperty(
  name = "applyLogin",
  type = "boolean",
  defaultValue = "true"
)
// Auto setup: at station start the service adds what the dashboard needs and is missing (wire-sheet positions,
// the alarm classes, the ux servlet) and never changes what exists. False turns that off.
@NiagaraProperty(
  name = "autoSetup",
  type = "boolean",
  defaultValue = "true"
)
// Deferred auto setup: the one-shot target of the Clock.schedule in stationStarted(). HIDDEN, so it is not an
// operator button; the scheduled call runs it with no user.
@NiagaraAction(
  name = "runAutoSetup",
  flags = Flags.HIDDEN
)
public class BModuleAService
  extends BAbstractService
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. Run build.sh; it invokes :slotomatic before :jar.
   */

  public BModuleAService() {}

  /**
   * Deliberately empty: the login is applied once, at station start (stationStarted below), never when the
   * service is added to a running station (the next start applies it).
   */
  @Override
  public void started() throws Exception
  {
    super.started();
  }

  /**
   * Station start: make the module's login the station's login page when applyLogin is true (LoginActivation
   * decides) and schedule the auto setup (it does nothing when autoSetup is false). The login is one slot write, so it runs here and
   * its save is scheduled; the setup walks components and runs later, from {@link #doRunAutoSetup}. Runs once all
   * components started, so WebService exists. A service added to a running station does nothing until the next start.
   */
  @Override
  public void stationStarted() throws Exception
  {
    super.stationStarted();
    boolean login = LoginActivator.apply(getApplyLogin());
    if (login) scheduleLoginSave();
    scheduleAutoSetup();   // the setup answers false at once when autoSetup is off
  }

  /**
   * The deferred auto setup (the scheduled call, not a button). Skipped when the service stopped or autoSetup is
   * false when it runs (AutoSetupActivator.apply checks the slot); a step that throws is logged and the station keeps what it has. A change asks for
   * the station save, which the login's pending save absorbs when both happen.
   */
  public void doRunAutoSetup(Context cx)
  {
    setupTicket = Clock.expiredTicket;
    if (!isRunning()) return;
    boolean setup = LoginActivation.guarded(LOG, "auto setup failed; the station is left as it was", () -> AutoSetupActivator.apply(this));
    if (setup) scheduleLoginSave();
  }

  /** Settle time before the deferred auto setup runs: after the start sequence, so its tree walk never holds it. */
  static final long SETUP_DELAY_MS = 3000L;

  /** The pending auto setup (expired = none). */
  private volatile Clock.Ticket setupTicket = Clock.expiredTicket;

  /** Schedule the auto setup once; guarded, so a problem here never escapes stationStarted(). */
  private void scheduleAutoSetup()
  {
    LoginActivation.guarded(LOG, "auto setup could not be scheduled; the next start tries again", () ->
    {
      setupTicket.cancel();
      setupTicket = Clock.schedule(this, BRelTime.make(Math.max(SETUP_DELAY_MS, 1L)), getAction("runAutoSetup"), null);
      return true;
    });
  }

  /** Settle time before the station save of a login activation, so it runs after the start sequence. */
  private static final long LOGIN_SAVE_DELAY_MS = 5000L;

  private static final Logger LOG = Logger.getLogger("ModuleA.login");

  /** The pending station save of a login activation (expired = none). */
  private volatile Clock.Ticket loginSaveTicket = Clock.expiredTicket;

  /** Save the station (its own save action) so the template survives a restart; one save pending at a time. */
  private void scheduleLoginSave()
  {
    // guarded: a problem here (an Error from a class that cannot load included) never escapes stationStarted()
    LoginActivation.guarded(LOG,
        "station changed at start but its save could not be scheduled; the next start applies the changes again", () ->
    {
      BStation station = Sys.getStation();
      if (station == null)
      {
        LOG.warning("station changed at start but its save was skipped (no station); the next start applies the changes again");
        return false;
      }
      loginSaveTicket.cancel();   // a later request replaces the pending save: one save covers both changes
      loginSaveTicket = Clock.schedule(station, BRelTime.make(Math.max(LOGIN_SAVE_DELAY_MS, 1L)), BStation.save, null);
      return true;
    });
  }

  /** Cancel a pending setup and login save when the service stops (a station stop drops them anyway). */
  @Override
  public void stopped() throws Exception
  {
    setupTicket.cancel();
    loginSaveTicket.cancel();
    super.stopped();
  }

  /** BAbstractService contract: the service type(s) this component provides. */
  @Override
  public Type[] getServiceTypes() { return new Type[] { TYPE }; }
}
