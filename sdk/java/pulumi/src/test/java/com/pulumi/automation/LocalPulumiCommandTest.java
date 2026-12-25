// Copyright 2026, Pulumi Corporation

package com.pulumi.automation;

import static org.assertj.core.api.Assertions.assertThat;

import java.io.IOException;
import java.net.InetSocketAddress;

import org.junit.jupiter.api.Test;

public class LocalPulumiCommandTest {
    @Test
    void serversListenOnLoopbackOnly() throws IOException {
        var server = LocalPulumiCommand.loopbackServerBuilder().build().start();
        try {
            assertThat(server.getListenSockets()).isNotEmpty()
                    .allSatisfy(address -> assertThat(((InetSocketAddress) address).getAddress().isLoopbackAddress()).isTrue());
        } finally {
            server.shutdownNow();
        }
    }
}
