/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/**
 * RpcAccess — the permission decisions of the endpoint, zero-Baja: the adapter reads the station's answers (a user, a
 * resolved component, its permissions for the caller) into booleans and this class decides.
 *
 * <p>The order is the rule: no user first; then a target the caller cannot read looks exactly like one that is not there
 * (a refusal never tells a caller which paths exist); only then the permission to write and the operator tier of the
 * slot. Reads of the station's permissions are on the TARGET, never on the endpoint or the user (types/servlet-write.md).</p>
 */
public final class RpcAccess
{
  public enum Verdict { OK, NO_USER, NOT_FOUND, FORBIDDEN, NOT_OPERATOR_SLOT }

  private RpcAccess() {}

  /** A read: a user, a target that resolved and that the caller may read. */
  public static Verdict read(boolean hasUser, boolean found, boolean operatorRead)
  {
    if (!hasUser) return Verdict.NO_USER;
    if (!found || !operatorRead) return Verdict.NOT_FOUND;
    return Verdict.OK;
  }

  /** A write: the read rules, then operator write on the target, then a slot with the operator flag. */
  public static Verdict write(boolean hasUser, boolean found, boolean operatorRead, boolean operatorWrite, boolean operatorSlot)
  {
    Verdict seen = read(hasUser, found, operatorRead);
    if (seen != Verdict.OK) return seen;
    if (!operatorWrite) return Verdict.FORBIDDEN;
    if (!operatorSlot) return Verdict.NOT_OPERATOR_SLOT;
    return Verdict.OK;
  }

  /** True for a refusal the adapter raises as a permission error; any other refusal is a bad argument. */
  public static boolean isPermissionRefusal(Verdict v)
  {
    return v == Verdict.NO_USER || v == Verdict.FORBIDDEN;
  }

  /** The stable word a caller sees for a verdict. */
  public static String code(Verdict v)
  {
    switch (v)
    {
      case OK: return "ok";
      case NO_USER: return "no-user";
      case NOT_FOUND: return "not-found";
      case FORBIDDEN: return "forbidden";
      default: return "not-operator-slot";
    }
  }
}
