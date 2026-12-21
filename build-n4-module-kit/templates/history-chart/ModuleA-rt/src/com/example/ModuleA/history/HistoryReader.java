/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history;

import com.example.ModuleA.history.model.HistoryAnswer;
import com.example.ModuleA.history.model.HistoryJson;
import com.example.ModuleA.history.model.HistoryRequest;
import com.example.ModuleA.history.model.RollupPlan;
import com.example.ModuleA.history.model.SeriesBuilder;
import javax.baja.collection.BITable;
import javax.baja.collection.TableCursor;
import javax.baja.history.BHistoryId;
import javax.baja.history.BHistoryRecord;
import javax.baja.history.BHistoryService;
import javax.baja.history.BIHistory;
import javax.baja.history.BNumericTrendRecord;
import javax.baja.history.HistoryException;
import javax.baja.history.HistorySpaceConnection;
import javax.baja.history.db.BHistoryDatabase;
import javax.baja.sys.BAbsTime;
import javax.baja.sys.Context;
import javax.baja.sys.ServiceNotFoundException;
import javax.baja.sys.Sys;

/**
 * HistoryReader — the Baja adapter of the history chart: one window of one history, answered as a
 * {@link HistoryAnswer}. Every decision is in {@code history.model} (range, rollup, point budget, record cap, JSON);
 * this class only opens the connection, asks the database for the window and feeds the records in.
 *
 * <ul>
 *   <li><b>The window is pushed down.</b> {@code timeQuery(history, from, to, true)} reads only the window, newest first; nothing here
 *       filters records by time in Java. [CERT-doc] {@code niagara-help/versions/4.15.6.20/devguide-clean/history.txt}
 *       (the Niagara 4 "History Query" example) and {@code HistorySpaceConnection.timeQuery}, which is inclusive of
 *       both end points. [ev: code HistorySpaceConnection.java:119-155]</li>
 *   <li><b>The caller's Context is passed through, never null.</b> The guide's own maintenance example opens
 *       {@code getDbConnection(null)} ([CERT-doc] {@code devguide-clean/history.txt}, the "History Maintenance"
 *       example); that is the example's shortcut, not a pattern for request code. The connection does not filter a
 *       read by user, so the read tests {@code hasOperatorRead()} on the history for that Context first.
 *       [ev: issue #1209]</li>
 *   <li><b>Everything that opens is closed.</b> The connection and the cursor are try-with-resources
 *       ([CERT-doc] {@code devguide-clean/collections.txt:101}); {@code getHistory} "may open resources which should
 *       be closed" by {@code BIHistory.close()}, so that is in a {@code finally}.
 *       [ev: code HistorySpaceConnection.java:25-36]</li>
 *   <li><b>A cursor reuses its record</b>; the loop copies the two primitives it needs before the next
 *       {@code next()}, so no {@code newCopy()} is kept.</li>
 *   <li><b>Run it on a request thread</b> (a servlet's, as {@code BModuleAHistoryServlet} does), never from
 *       {@code changed()}, {@code execute()}, {@code atSteadyState()} or an {@code ASYNC} action: those run on the
 *       engine thread, which a window read can block. [ev: corpus B806 §806.1]</li>
 * </ul>
 */
public final class HistoryReader
{
  /** The most records one request reads: the newest of the window. */
  static final int RECORD_CAP = 200_000;

  private HistoryReader() {}

  /** Reads {@code req}'s window; {@code cx} is the caller's Context (the servlet's {@code WebOp}). */
  public static HistoryAnswer read(HistoryRequest req, Context cx)
  {
    BHistoryDatabase db;
    try {
      db = ((BHistoryService) Sys.getService(BHistoryService.TYPE)).getDatabase();
    } catch (ServiceNotFoundException e) {
      return HistoryAnswer.unavailable();
    }
    if (db == null) return HistoryAnswer.unavailable();
    try (HistorySpaceConnection conn = db.getConnection(cx)) {
      BIHistory history = conn.getHistory(BHistoryId.make(req.id()));
      if (history == null) return HistoryAnswer.notFound();
      try {
        if (!history.getPermissions(cx).hasOperatorRead()) return HistoryAnswer.forbidden();
        return window(conn, history, req);
      } finally {
        history.close();
      }
    } catch (HistoryException e) {
      return HistoryAnswer.unavailable();
    }
  }

  private static HistoryAnswer window(HistorySpaceConnection conn, BIHistory history, HistoryRequest req)
  {
    long first = millis(conn.getFirstTimestamp(history));
    long last = millis(conn.getLastTimestamp(history));
    long estimate = RollupPlan.estimate(conn.getRecordCount(history), first, last, req.fromMillis(), req.toMillis());
    SeriesBuilder series = new SeriesBuilder(RollupPlan.choose(req.spanMillis(), estimate, req.maxPoints()),
        req.maxPoints(), RECORD_CAP);
    BAbsTime from = BAbsTime.make(req.fromMillis());
    BAbsTime to = BAbsTime.make(req.toMillis());
    BITable<BHistoryRecord> table = conn.timeQuery(history, from, to, true);   // newest first
    if (table != null) {
      try (TableCursor<BHistoryRecord> cursor = table.cursor()) {
        while (cursor.next()) {
          BHistoryRecord record = cursor.get();
          if (!(record instanceof BNumericTrendRecord)) return HistoryAnswer.notNumeric();
          if (!series.add(record.getTimestamp().getMillis(), ((BNumericTrendRecord) record).getValue())) break;
        }
      }
    }
    return HistoryAnswer.ok(
        HistoryJson.series(req.id(), req.range(), req.fromMillis(), req.toMillis(), series.finish()));
  }

  private static long millis(BAbsTime t)
  {
    return t == null || t.isNull() ? 0L : t.getMillis();
  }
}
