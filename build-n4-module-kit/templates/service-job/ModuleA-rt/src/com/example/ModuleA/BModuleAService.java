/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Action;
import javax.baja.sys.BAbstractService;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;
import javax.baja.util.BIRestrictedComponent;

/**
 * BModuleAService — a station service that exports a list of names to a file in a background job
 * (types/service.md, types/logic-authoring.md § Background jobs).
 *
 * <p>Registered under {@code Services} by placement; BIRestrictedComponent keeps it to one instance, directly
 * under Services (its default check, a framework diagnostic on a mis-drop). {@code exportNow} is OPERATOR, so an
 * operator or a link can start it; the work runs in {@link BModuleAExportJob}, never on the thread that invoked
 * the action.</p>
 *
 * <p>{@code fileName} is the operator's to set and takes a plain {@code .csv} name only. An export file that already
 * exists is never replaced unless {@code overwrite} is true (default false, and writing it needs admin): the job fails
 * with a message that names the file.</p>
 */
@NiagaraType
@NiagaraProperty(name = "fileName", type = "String", defaultValue = "\"ModuleA-export.csv\"", flags = Flags.OPERATOR)
@NiagaraProperty(name = "overwrite", type = "boolean", defaultValue = "false")
@NiagaraProperty(name = "pointNames", type = "String", defaultValue = "", flags = Flags.OPERATOR)
@NiagaraAction(name = "exportNow", flags = Flags.OPERATOR)
public final class BModuleAService
  extends BAbstractService
  implements BIRestrictedComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  public BModuleAService() {}

  /** Mandatory and never empty: the service registers under each type returned, and a lookup finds it by one. */
  @Override
  public Type[] getServiceTypes()
  {
    return new Type[] { TYPE };
  }

  /**
   * Starts one export. The job is submitted with the invoking {@code cx}, so the job's user and audit record are the
   * caller's and every file write in {@link BModuleAExportJob#run} carries it (types/security.md § 2.4, worker
   * threads keep the caller's Context). Submitting a job with a user Context invokes the JobService's hidden submit
   * action, which may need more than OPERATOR on the JobService for the user who pressed the action
   * (types/logic-authoring.md § BJob submission rule; that need is read from the code, not run on a station): if
   * an operator is refused, grant the user the invoke on the JobService rather than submit with a null Context.
   */
  public void doExportNow(Context cx)
  {
    if (!getEnabled()) return;
    new BModuleAExportJob(this).submit(cx);
  }
}
