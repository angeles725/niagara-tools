package demo;
import javax.baja.sys.*;
public final class Owner extends BComponent {
  private Clock.Ticket ticket;
  public void arm() { Clock.schedule(this, BRelTime.makeSeconds(5), armed, null); }
  // the ticket is discarded: discarded-ticket FAILs
}
