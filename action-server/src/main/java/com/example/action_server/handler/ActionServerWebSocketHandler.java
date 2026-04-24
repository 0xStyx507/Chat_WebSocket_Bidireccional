package com.example.action_server.handler;

import com.example.action_server.dto.ActionRequest;
import com.example.action_server.dto.ActionResponse;
import com.example.action_server.gui.ServerGUI;
import com.fasterxml.jackson.databind.ObjectMapper;
import lombok.Setter;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Component;
import org.springframework.web.socket.CloseStatus;
import org.springframework.web.socket.TextMessage;
import org.springframework.web.socket.WebSocketSession;
import org.springframework.web.socket.handler.TextWebSocketHandler;

import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

@Slf4j
@Component
public class ActionServerWebSocketHandler extends TextWebSocketHandler {

    private final ObjectMapper mapper = new ObjectMapper();
    private final Set<WebSocketSession> sessions = ConcurrentHashMap.newKeySet();
    @Setter
    private ServerGUI gui;

    @Override
    public void afterConnectionEstablished(WebSocketSession session) {
        sessions.add(session);
        log.info("Cliente conectado: {}. Total: {}", session.getId(), sessions.size());
        if (gui != null) {
            gui.updateClientCount(sessions.size());
            gui.appendMessage("Sistema", "Nuevo cliente conectado");   // ← 2 argumentos
        }
    }

    @Override
    public void afterConnectionClosed(WebSocketSession session, CloseStatus status) {
        sessions.remove(session);
        log.info("Cliente desconectado: {}. Total: {}", session.getId(), sessions.size());
        if (gui != null) {
            gui.updateClientCount(sessions.size());
            gui.appendMessage("Sistema", "Cliente desconectado");      // ← 2 argumentos
        }
    }

    @Override
    protected void handleTextMessage(WebSocketSession session, TextMessage message) throws Exception {
        ActionRequest request = mapper.readValue(message.getPayload(), ActionRequest.class);
        String incoming = request.getAction();
        log.info("Mensaje de {}: {}", session.getId(), incoming);

        // Mostrar en la GUI del servidor
        if (gui != null) gui.appendMessage("Cliente", incoming);       // ← 2 argumentos

        // Procesar la acción (eco o comando predefinido)
        String responseText;
        switch (incoming.toUpperCase()) {
            case "TIME" -> responseText = "Hora del servidor: " + LocalDateTime.now().format(DateTimeFormatter.ofPattern("HH:mm:ss"));
            case "DATE" -> responseText = "Fecha: " + LocalDateTime.now().format(DateTimeFormatter.ISO_LOCAL_DATE);
            case "HELLO" -> responseText = "¡Hola! El servidor está activo.";
            default -> responseText = "El servidor recibió: " + incoming;
        }

        // Responder al cliente que envió el mensaje
        ActionResponse response = ActionResponse.builder()
                .response(responseText)
                .timestamp(LocalDateTime.now().format(DateTimeFormatter.ISO_LOCAL_DATE_TIME))
                .build();
        session.sendMessage(new TextMessage(mapper.writeValueAsString(response)));

        // También mostramos la respuesta automática en la GUI del servidor
        if (gui != null) gui.appendMessage("Servidor (auto)", responseText); // ← 2 argumentos
    }

    /**
     * Envía un mensaje a todos los clientes (broadcast desde la GUI del servidor).
     */
    public void broadcastFromServer(String text) {
        if (text.isEmpty()) return;
        // Quitamos el prefijo "[Servidor]" porque la GUI del cliente ya pone "Servidor:"
        ActionResponse response = ActionResponse.builder()
                .response(text)   // ← solo el texto, sin prefijo extra
                .timestamp(LocalDateTime.now().format(DateTimeFormatter.ISO_LOCAL_DATE_TIME))
                .build();
        try {
            TextMessage msg = new TextMessage(mapper.writeValueAsString(response));
            for (WebSocketSession session : sessions) {
                if (session.isOpen()) {
                    session.sendMessage(msg);
                }
            }
        } catch (Exception e) {
            log.error("Error en broadcast", e);
        }
    }
}