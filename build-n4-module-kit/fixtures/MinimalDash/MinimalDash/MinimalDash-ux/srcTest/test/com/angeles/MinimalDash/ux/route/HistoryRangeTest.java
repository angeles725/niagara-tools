/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.angeles.MinimalDash.ux.route;

import org.junit.Test;
import static org.junit.Assert.*;

/**
 * The server-side allow-list of history ranges (types/dashboard.md, open detail view): 1 h, 6 h and 24 h are the
 * only ranges the servlet accepts; anything else is a plain 400 and no query. Pure JUnit, no station.
 */
public class HistoryRangeTest
{
  @Test
  public void allowedRangesMapToTheirMilliseconds()
  {
    assertEquals(3600000L, HistoryRange.millis("1h"));
    assertEquals(21600000L, HistoryRange.millis("6h"));
    assertEquals(86400000L, HistoryRange.millis("24h"));
  }

  @Test
  public void anyOtherValueIsRejected()
  {
    String[] bad = { null, "", " ", "2h", "48h", "1H", "1h ", "1", "h", "-1h", "0h", "1h;6h", "1h,6h", "all", "0", "86400000" };
    for (String value : bad) {
      assertEquals("range " + value, HistoryRange.REJECTED, HistoryRange.millis(value));
      assertFalse("range " + value, HistoryRange.isAllowed(value));
    }
  }

  @Test
  public void theDefaultIsAllowedAndTheMessageNamesEveryRange()
  {
    assertTrue(HistoryRange.isAllowed(HistoryRange.DEFAULT));
    assertEquals("range must be one of 1h, 6h, 24h", HistoryRange.badRequestText());
  }
}
