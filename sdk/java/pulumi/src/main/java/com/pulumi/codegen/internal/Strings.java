package com.pulumi.codegen.internal;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;

public class Strings {
    /**
     * Returns the hex-encoded SHA-1 digest of {@code s}, matching the behavior of
     * PCL's {@code sha1()} builtin.
     */
    public static String computeSHA1(String s) {
        final MessageDigest digest;
        try {
            digest = MessageDigest.getInstance("SHA-1");
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException("SHA-1 algorithm not available", e);
        }
        var bytes = digest.digest(s.getBytes(StandardCharsets.UTF_8));
        var sb = new StringBuilder(bytes.length * 2);
        for (var b : bytes) {
            sb.append(Character.forDigit((b >> 4) & 0xF, 16));
            sb.append(Character.forDigit(b & 0xF, 16));
        }
        return sb.toString();
    }

    /**
     * Returns the number of Unicode grapheme clusters in {@code s}, matching the
     * behavior of PCL's {@code length()} on strings.
     *
     * <p>Implements a simple grapheme cluster counter: combining marks merge with
     * the preceding base, and a Zero-Width Joiner (U+200D) fuses the next code
     * point into the current cluster.
     */
    public static int length(String s) {
        int count = 0;
        boolean prevZwj = false;
        int i = 0;
        while (i < s.length()) {
            int cp = s.codePointAt(i);
            i += Character.charCount(cp);
            if (prevZwj) {
                prevZwj = false;
                continue;
            }
            if (cp == 0x200D) {
                prevZwj = true;
                continue;
            }
            int category = Character.getType(cp);
            if (category == Character.NON_SPACING_MARK
                    || category == Character.COMBINING_SPACING_MARK
                    || category == Character.ENCLOSING_MARK) {
                continue;
            }
            count++;
        }
        return count;
    }
}
