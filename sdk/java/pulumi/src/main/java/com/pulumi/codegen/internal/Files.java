package com.pulumi.codegen.internal;

import java.io.File;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Paths;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Base64;
import java.util.List;

public class Files {
    public static String readFile(String path) {
        return new String(readAllBytes(path), StandardCharsets.UTF_8);
    }

    public static String fileBase64(String path) {
        return Base64.getEncoder().encodeToString(readAllBytes(path));
    }

    public static String fileBase64Sha256(String path) {
        final MessageDigest digest;
        try {
            digest = MessageDigest.getInstance("SHA-256");
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException("SHA-256 algorithm not available", e);
        }
        return Base64.getEncoder().encodeToString(digest.digest(readAllBytes(path)));
    }

    private static byte[] readAllBytes(String path) {
        try {
            return java.nio.file.Files.readAllBytes(Paths.get(path));
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    /**
     * Accepts a path to a directory and returns a list of the names of
     * the files within that directory. This function maps to the readDir(...) function
     * from PCL.
     */
    public static List<KeyedValue<String>> readDir(String directoryPath) {
        var results = new ArrayList<KeyedValue<String>>();
        var files = new File(directoryPath).listFiles();
        if (files == null) {
            return results;
        }
        int counter = 0;
        for (var file : files) {
            if (file.isFile()) {
                var key = String.valueOf(counter);
                var fileName = file.getName();
                results.add(KeyedValue.create(key, fileName));
            }
        }

        return results;
    }
}
