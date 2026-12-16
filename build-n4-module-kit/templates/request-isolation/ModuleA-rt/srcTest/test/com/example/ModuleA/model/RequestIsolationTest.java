package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.TimeUnit;
import org.junit.ComparisonFailure;
import org.junit.Test;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertThrows;
import static org.junit.Assert.assertTrue;

/** One servlet instance, one synthetic caller per worker. No HTTP server or station. */
public final class RequestIsolationTest {
  private static final int USERS = 8;

  @Test
  public void eachCallerGetsOnlyItsOwnAnswer() throws Exception {
    checkReplies(user -> "reading-" + user);
  }

  @Test
  public void aSwappedAnswerFailsTheCallerCheck() {
    // Only the last response is wrong: checking just the first result would miss it.
    int last = USERS - 1;
    ComparisonFailure mismatch = assertThrows(ComparisonFailure.class, () ->
        checkReplies(user -> "reading-" + (user == last ? 0 : user)));
    assertEquals("user-" + last + ":reading-" + last, mismatch.getExpected());
    assertEquals("user-" + last + ":reading-0", mismatch.getActual());
  }

  private static void checkReplies(ReadingServlet.Store store) throws Exception {
    CyclicBarrier inside = new CyclicBarrier(USERS);
    ReadingServlet servlet = new ReadingServlet(user -> {
      // Every request has entered this same handler before any lookup returns.
      inside.await(5, TimeUnit.SECONDS);
      return store.read(user);
    });
    ExecutorService workers = Executors.newFixedThreadPool(USERS);
    try {
      List<Future<String>> replies = new ArrayList<>();
      for (int i = 0; i < USERS; i++) {
        final int user = i;
        replies.add(workers.submit(() -> servlet.get(user)));
      }
      for (int i = 0; i < USERS; i++) {
        String reply = replies.get(i).get(10, TimeUnit.SECONDS);
        assertEquals("user-" + i + ":reading-" + i, reply);
      }
    } finally {
      workers.shutdownNow();
      assertTrue("request workers did not stop", workers.awaitTermination(5, TimeUnit.SECONDS));
    }
  }
}
