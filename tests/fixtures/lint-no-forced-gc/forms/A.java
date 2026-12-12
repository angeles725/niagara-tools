package com.x;
class A {
  void a() { System.gc(); }
  void b() { Runtime.getRuntime().gc(); }
  void c() { Runtime.gc(); }
}
