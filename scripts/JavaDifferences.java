import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.regex.Pattern;

/** Explain JavaReference differences without changing its matching decisions. */
public class JavaDifferences {
    static final String INPUT = "key\towner\tkind\tsignature\tparameters\tsummary\treferenceLine\tcandidateLine\tstatus";
    static final String OUTPUT = "key\towner\tkind\tsignature\tstatus\tline\thint\totherLine";
    static final String IDENT = "\\p{javaJavaIdentifierStart}\\p{javaJavaIdentifierPart}*";
    static final Pattern NAME = Pattern.compile(IDENT + "(?:\\." + IDENT + ")*");
    static final Pattern LINE = Pattern.compile("[1-9][0-9]*");
    static final Set<String> ERRORS = Set.of("ambiguous", "syntax", "owner-mismatch");
    static final Set<String> KINDS = Set.of("method", "constructor", "field", "type");

    record Shape(String key, String owner, String kind, String simple) {}
    record Row(String key, String owner, String kind, String signature, String status, String line) {
        Shape shape() {
            var simple = NAME.matcher(signature).replaceAll(m -> {
                String name = m.group();
                return java.util.regex.Matcher.quoteReplacement(name.substring(name.lastIndexOf('.') + 1));
            });
            return new Shape(key, owner, kind, simple);
        }

        String explain(List<Row> group) {
            String hint = "review", otherLine = "";
            if (ERRORS.contains(status)) hint = "unavailable";
            else if (kind.equals("constructor") && signature.endsWith("()")) hint = "no-arg-constructor";
            else if (group.size() == 2) {
                var other = group.get(0) == this ? group.get(1) : group.get(0);
                if (!status.equals(other.status) && qualificationOnly(signature, other.signature)) {
                    hint = "qualification";
                    otherLine = other.line;
                }
            }
            return String.join("\t", key, owner, kind, signature, status, line, hint, otherLine);
        }
    }

    // Shape equality checks the punctuation and final identifiers. Do not equate
    // e.g. a.Map with b.Map, even if no other overload is present.
    static boolean qualificationOnly(String a, String b) {
        if (a.equals(b)) return false;
        var left = NAME.matcher(a);
        var right = NAME.matcher(b);
        while (left.find()) {
            if (!right.find()) return false;
            String x = left.group(), y = right.group();
            if (!x.equals(y) && !x.endsWith("." + y) && !y.endsWith("." + x)) return false;
        }
        return !right.find();
    }

    static boolean valid(String[] f) {
        if (f.length != 9 || f[0].isBlank() || f[1].isBlank()) return false;
        if (ERRORS.contains(f[8])) {
            for (int i = 2; i < 8; i++) if (!f[i].isEmpty()) return false;
            return true;
        }
        if (!KINDS.contains(f[2]) || f[3].isBlank()) return false;
        boolean ref = LINE.matcher(f[6]).matches(), view = LINE.matcher(f[7]).matches();
        return switch (f[8]) {
            case "matched" -> ref && view;
            case "reference-only" -> ref && f[7].isEmpty();
            case "candidate-only" -> view && f[6].isEmpty() && f[4].isEmpty() && f[5].isEmpty();
            default -> false;
        };
    }

    static void report(Path file) throws IOException {
        var groups = new HashMap<Shape, List<Row>>();
        var rows = new ArrayList<Row>();
        if (!Files.isRegularFile(file, LinkOption.NOFOLLOW_LINKS)) throw new IOException();
        try (var reader = new BufferedReader(new InputStreamReader(
                Files.newInputStream(file, LinkOption.NOFOLLOW_LINKS), StandardCharsets.UTF_8.newDecoder()))) {
            if (!INPUT.equals(reader.readLine())) throw new IllegalArgumentException("invalid JavaReference header");
            int number = 1;
            for (String line; (line = reader.readLine()) != null;) {
                number++;
                var f = line.split("\t", -1);
                if (!valid(f)) throw new IllegalArgumentException("invalid JavaReference row " + number);
                if (f[8].equals("matched")) continue;
                var row = new Row(f[0], f[1], f[2], f[3], f[8], f[6] + f[7]);
                rows.add(row);
                groups.computeIfAbsent(row.shape(), ignored -> new ArrayList<>()).add(row);
            }
        }
        var out = new BufferedWriter(new OutputStreamWriter(System.out, StandardCharsets.UTF_8));
        out.write(OUTPUT + "\n");
        for (var row : rows) out.write(row.explain(groups.get(row.shape())) + "\n");
        out.flush();
        if (System.out.checkError()) throw new IOException();
    }

    public static void main(String[] args) {
        String help = "Usage: java scripts/JavaDifferences.java report.tsv\n"
                + "Explain unmatched JavaReference rows. Hints are not type resolution or proof of behavior.";
        if (args.length == 1 && args[0].equals("--help")) {
            System.out.println(help);
            return;
        }
        try {
            if (args.length != 1) throw new IllegalArgumentException(help);
            report(Path.of(args[0]));
        } catch (IllegalArgumentException | IOException e) {
            System.err.println("JavaDifferences: " + (e instanceof IOException ? "cannot read UTF-8 report or write output" : e.getMessage()));
            System.exit(2);
        }
    }
}
