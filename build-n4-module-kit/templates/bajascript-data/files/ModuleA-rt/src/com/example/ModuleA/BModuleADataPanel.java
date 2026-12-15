/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import com.example.ModuleA.model.PanelPoints;
import java.util.Map;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.rpc.NiagaraRpc;
import javax.baja.rpc.Transport;
import javax.baja.rpc.TransportType;
import javax.baja.sys.BComponent;
import javax.baja.sys.Context;

/**
 * BModuleADataPanel — the component the watch view (ModuleA-ux) opens on: a list of points and a server-side call that
 * answers it. Drop one anywhere in the station and write the points into {@code points}, one slot ORD per line, e.g.
 * {@code station:|slot:/Drivers/Fan1/Out}. The view is an agent on this type, so the station offers it as a view of the panel.
 *
 * <p>{@link #pointList} is the call the page makes (BajaScript {@code panel.rpc('pointList')}): read only, asks the station for
 * {@code r} on this component, serves BOX (the wire BajaScript rides), and returns the list {@link PanelPoints} accepted.
 * The page then resolves those ORDs as the signed-in user, so the station still decides what each user may read.</p>
 */
@NiagaraType
// The points the view shows: slot ORDs of the station, one per line (commas work too). At most 50 are used.
@NiagaraProperty(
  name = "points",
  type = "String",
  defaultValue = ""
)
public class BModuleADataPanel
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. Run build.sh; it invokes :slotomatic before :jar.
   */

  public BModuleADataPanel() {}

  /** The validated, bounded list of points of this panel. The last parameter is the caller's Context (the station finds the method by it). */
  @NiagaraRpc(
    permissions = "r",
    transports = { @Transport(type = TransportType.box) }
  )
  public Map<String, Object> pointList(Context cx)
  {
    return PanelPoints.reply(PanelPoints.parse(getPoints()));
  }
}
