/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/**
 * DataAccess — who may read what and the HTTP status of each answer, zero-Baja: the servlet reads the station's answers
 * (the caller from the WebOp, a resolved component, its permissions for that caller) into booleans and this class decides.
 *
 * <p>The order is the rule: no user first, answered 401 for the whole request (a lost session, not a login page); then a
 * target the caller cannot read looks exactly like one that is not there, so a refusal never tells a caller which paths
 * exist. The permission read is on the TARGET, never on the servlet or the user (types/servlet-write.md).</p>
 */
public final class DataAccess
{
  public enum Verdict { OK, NO_USER, NOT_FOUND }

  private DataAccess() {}

  public static Verdict read(boolean hasUser, boolean found, boolean operatorRead)
  {
    if (!hasUser) return Verdict.NO_USER;
    if (!found || !operatorRead) return Verdict.NOT_FOUND;
    return Verdict.OK;
  }

  /** The HTTP status of a verdict: 401 for a lost session, never a redirect or a page of HTML. */
  public static int status(Verdict v)
  {
    switch (v)
    {
      case OK: return 200;
      case NO_USER: return 401;
      default: return 404;
    }
  }

  /** The stable word a caller sees for a verdict. */
  public static String code(Verdict v)
  {
    switch (v)
    {
      case OK: return "ok";
      case NO_USER: return "session";
      default: return "not-found";
    }
  }
}
