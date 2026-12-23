/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BAbstractService;
import javax.baja.sys.Type;
import javax.baja.util.BIRestrictedComponent;

import com.example.ModuleA.model.ModuleAGate;

/**
 * BModuleAService — a station service (types/service.md). It is registered by placement, under {@code Services};
 * BIRestrictedComponent keeps it to one instance.
 */
@NiagaraType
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
   * Acquire here what the service needs. Other services are registered; ordinary components have not started yet.
   * A throw from here is only logged, so catch a failure and report it with {@code configFail(cause)}.
   */
  @Override
  public void serviceStarted()
    throws Exception
  {
    gate.start();
  }

  /** Release here what {@link #serviceStarted()} acquired. */
  @Override
  public void serviceStopped()
    throws Exception
  {
    gate.stop();
  }

  /** Ask this before any work: disabling the service or a fault does not stop it (types/service.md § 4). */
  public boolean mayWork()
  {
    return gate.mayWork(isOperational());
  }

  private final ModuleAGate gate = new ModuleAGate();
}
