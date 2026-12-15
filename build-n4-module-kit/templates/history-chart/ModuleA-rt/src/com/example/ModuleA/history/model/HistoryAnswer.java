/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

/**
 * HistoryAnswer — how a read ended: an HTTP status and the JSON body (zero-Baja).
 *
 * <p>The Baja adapter returns one of these and the servlet writes it, so what a client can see in every outcome is
 * fixed here and pinned by a test. A refusal names no station detail and never echoes the requested id.</p>
 */
public final class HistoryAnswer
{
  public final int status;
  public final String body;

  private HistoryAnswer(int status, String body)
  {
    this.status = status;
    this.body = body;
  }

  public static HistoryAnswer ok(String json) { return new HistoryAnswer(200, json); }

  public static HistoryAnswer badRequest(String text) { return new HistoryAnswer(400, HistoryJson.error(text)); }

  public static HistoryAnswer forbidden()
  {
    return new HistoryAnswer(403, HistoryJson.error("no read permission on this history"));
  }

  public static HistoryAnswer notFound() { return new HistoryAnswer(404, HistoryJson.error("no such history")); }

  public static HistoryAnswer notNumeric()
  {
    return new HistoryAnswer(422, HistoryJson.error("the history does not hold numbers"));
  }

  public static HistoryAnswer unavailable()
  {
    return new HistoryAnswer(503, HistoryJson.error("the history service is not available"));
  }
}
