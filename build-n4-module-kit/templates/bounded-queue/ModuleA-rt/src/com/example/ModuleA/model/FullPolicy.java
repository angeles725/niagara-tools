/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/**
 * What a full queue does with the item that does not fit. The choice is the module's, made once and written
 * down; the queue's own answer is an exception ({@code QueueFullException}), which is no policy.
 */
public enum FullPolicy
{
  /** The new item is discarded and counted; what is queued stays. Right when the oldest item is the one in use. */
  DROP_NEW,

  /** The oldest item is discarded and counted, the new one is queued. Right for a stream where the latest wins. */
  DROP_OLDEST,

  /** The item is handed back to the caller, who reports it (a fault, an error to the user). Counted apart. */
  REFUSE
}
