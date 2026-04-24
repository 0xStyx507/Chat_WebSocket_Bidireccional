package com.example.action_client.handler;

import com.example.action_client.dto.ActionRequest;
import com.example.action_client.gui.ClientGUI;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import lombok.extern.slf4j.Slf4j;
import org.springframework.web.socket.CloseStatus;
import org.springframework.web.socket.TextMessage;
import org.springframework.web.socket.WebSocketSession;
import org.springframework.web.socket.handler.TextWebSocketHandler;

@Slf4j
public class ClientWebSocketHandler extends TextWebSocketHandler {

    private final ObjectMapper mapper = new ObjectMapper();
    private final ClientGUI gui;
    private WebSocketSession session;

    public ClientWebSocketHandler(ClientGUI gui) {
        this.gui = gui;
    }

    @Override
    public void afterConnectionEstablished(WebSocketSession session) {
        this.session = session;
        log.info("Conectado al servidor: {}", session.getId());
        gui.onConnectionStatusChange("● Conectado", true);
        gui.appendMessage("Sistema", "Conectado al servidor.");
    }

    @Override
    protected void handleTextMessage(WebSocketSession session, TextMessage message) {
        try {
            JsonNode json = mapper.readTree(message.getPayload());
            String response = json.has("response") ? json.get("response").asText() : message.getPayload();
            // Mostrar como mensaje del servidor
            gui.appendMessage("Servidor", response);
        } catch (Exception e) {
            gui.appendMessage("Error", "Error parseando mensaje: " + e.getMessage());
        }
    }

    @Override
    public void handleTransportError(WebSocketSession session, Throwable exception) {
        log.error("Error de conexión", exception);
        gui.appendMessage("Sistema", "Error: " + exception.getMessage());
        gui.onConnectionStatusChange("Error", false);
    }

    @Override
    public void afterConnectionClosed(WebSocketSession session, CloseStatus status) {
        log.info("Conexión cerrada: {}", status);
        gui.appendMessage("Sistema", "Desconectado del servidor.");
        gui.onConnectionStatusChange("Desconectado", false);
    }

    public void sendAction(String action) {
        if (session != null && session.isOpen()) {
            try {
                String json = mapper.writeValueAsString(new ActionRequest(action));
                session.sendMessage(new TextMessage(json));
            } catch (Exception e) {
                gui.appendMessage("Error", "Error al enviar: " + e.getMessage());
            }
        } else {
            gui.appendMessage("Sistema", "No hay conexión con el servidor.");
        }
    }
}