import com.tridium.bql.compiler.BqlTokenizer;
import com.tridium.bql.compiler.Constants;
import com.tridium.bql.compiler.RuntimeCompilerException;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.PrintStream;
import java.util.Base64;

/**
 * bql-lex helper (issue #1556): reads one base64 UTF-8 query per line on stdin and prints one line per query, OK
 * or FAIL, a tab and the tokenizer's own message. One JVM start serves every query. It runs the lexer only:
 * BqlTokenizer needs no booted station, BqlParser and BOrd.parse do.
 */
public class BqlLexHelper {
  public static void main(String[] args) throws Exception {
    BufferedReader in = new BufferedReader(new InputStreamReader(System.in, "UTF-8"));
    PrintStream out = new PrintStream(System.out, false, "UTF-8");
    for (String line = in.readLine(); line != null; line = in.readLine()) {
      out.println(lex(new String(Base64.getDecoder().decode(line.trim()), "UTF-8")));
    }
    out.flush();
  }

  private static String lex(String query) {
    try {
      BqlTokenizer tokens = new BqlTokenizer(query);
      for (int n = 0; n <= query.length() + 1; n++) {
        if (tokens.next().type == Constants.EOF) return "OK";
      }
      return "FAIL\ttokenizer did not reach the end of the query";
    } catch (RuntimeCompilerException e) {
      return "FAIL\t" + oneLine(e.toDisplay());
    } catch (Throwable e) {
      return "FAIL\t" + e.getClass().getSimpleName() + ": " + oneLine(String.valueOf(e.getMessage()));
    }
  }

  private static String oneLine(String s) {
    return s.replaceAll("\\s+", " ").trim();
  }
}
