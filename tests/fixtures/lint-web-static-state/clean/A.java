public class BPanelServlet extends BWebServlet {
  public static final Type TYPE = Sys.loadType(BPanelServlet.class);
  private static final String BASE = "station:|slot:/Services/";
  private static final Map<String, String> SEEN = new ConcurrentHashMap<>();
  private static final ThreadLocal<SimpleDateFormat> FMT = new ThreadLocal<>();
}
class Util {
  static int counter;
}
