package com.x;
import javax.baja.util.CoalesceQueue;
import javax.baja.util.Queue;
import javax.baja.util.Worker;
class A {
  private final Queue q = new Queue();
  private final CoalesceQueue c = new CoalesceQueue();
  private final Queue sized = new Queue(100);
  private final CoalesceQueue sizedC = new CoalesceQueue(100);
  private final Queue split = new
      javax.baja.util.Queue ( );
  private final Worker w = new Worker(q);
}
