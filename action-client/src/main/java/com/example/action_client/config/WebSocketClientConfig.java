package com.example.action_client.config;

import com.example.action_client.gui.ClientGUI;
import com.example.action_client.handler.ClientWebSocketHandler;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.socket.client.WebSocketConnectionManager;
import org.springframework.web.socket.client.standard.StandardWebSocketClient;

@Configuration
public class WebSocketClientConfig {

    @Value("${ws.server.host}")
    private String host;

    @Value("${ws.server.port}")
    private int port;

    @Value("${ws.server.path}")
    private String path;

    @Bean
    public ClientGUI clientGUI() {
        return new ClientGUI();
    }

    @Bean
    public ClientWebSocketHandler clientWebSocketHandler(ClientGUI gui) {
        return new ClientWebSocketHandler(gui);
    }

    @Bean
    public WebSocketConnectionManager webSocketConnectionManager(ClientWebSocketHandler handler) {
        String url = String.format("ws://%s:%d%s", host, port, path);
        WebSocketConnectionManager manager = new WebSocketConnectionManager(
                new StandardWebSocketClient(), handler, url);
        manager.setAutoStartup(true);
        return manager;
    }
}