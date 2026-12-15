/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.ux;

import javax.baja.naming.BOrd;
import javax.baja.nre.annotations.AgentOn;
import javax.baja.nre.annotations.NiagaraSingleton;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BSingleton;
import javax.baja.sys.Context;
import javax.baja.web.BIFormFactorMax;
import javax.baja.web.js.BIJavaScript;
import javax.baja.web.js.JsInfo;

/**
 * BModuleADataView — registers the watch widget (rc/js/ModuleAWatch.js) as a view of {@code ModuleA:ModuleADataPanel}. It
 * has no behaviour of its own: it tells the framework which JavaScript module renders the panel, in Workbench, Hx and the
 * HTML5 profile. A singleton, so one instance serves every panel. {@code requiredPermissions} only decides whether the view is
 * offered; the station checks the user's permissions on every call the widget makes.
 *
 * <p>The JsInfo names the one plain script, with no build step. A larger widget moves to the standard grunt toolchain and
 * names its BJsBuild too (types/wb-widgets.md § -ux module JS toolchain).</p>
 */
@NiagaraType(agent = @AgentOn(types = "ModuleA:ModuleADataPanel", requiredPermissions = "r"))
@NiagaraSingleton
public final class BModuleADataView
  extends BSingleton
  implements BIJavaScript, BIFormFactorMax
{
  /*
   * Pre-slotomatic state: the AUTO region is absent (the TYPE and getType() are generated).
   */

  private BModuleADataView() {}

  @Override
  public JsInfo getJsInfo(Context cx) { return JS_INFO; }

  private static final JsInfo JS_INFO = JsInfo.make(BOrd.make("module://ModuleA/rc/js/ModuleAWatch.js"));
}
