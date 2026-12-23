package com.x;
import javax.baja.sys.*;
public final class BHeat extends BComponent {
    void execute() { if (inDefrost) return; getResistanceOut().setValue(false); }
}
