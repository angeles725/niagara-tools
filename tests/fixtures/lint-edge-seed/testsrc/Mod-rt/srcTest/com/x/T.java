package com.x;
class T extends BComponent { void changed(Property p, Context cx) { boolean in = f(); if (in && !last) { go(); } last = in; } boolean last; }
