import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

class LabelSnapshot {
    static List<String> snapshotBefore(List<String> labels) {
        return Collections.unmodifiableList(labels);
    }

    static List<String> snapshotAfter(List<String> labels) {
        return List.copyOf(labels);
    }

    public static void main(String[] args) {
        List<String> source = new ArrayList<>(List.of("draft"));
        List<String> before = snapshotBefore(source);
        List<String> after = snapshotAfter(source);
        source.add("sent");

        if (!before.equals(List.of("draft", "sent")) || !after.equals(List.of("draft"))) {
            throw new AssertionError("Unexpected labels: before=" + before + "; after=" + after);
        }
        System.out.println("before=" + before + "; after=" + after);
    }
}
