package com.example.action_server.gui;

import com.example.action_server.handler.ActionServerWebSocketHandler;
import lombok.Setter;
import org.springframework.stereotype.Component;

import javax.swing.*;
import javax.swing.border.EmptyBorder;
import javax.swing.border.LineBorder;
import java.awt.*;
import java.awt.event.KeyAdapter;
import java.awt.event.KeyEvent;
import java.time.LocalTime;
import java.time.format.DateTimeFormatter;

@Component
public class ServerGUI extends JFrame {

    private JTextArea chatArea;
    private JTextField inputField;
    private JButton sendButton;
    private JLabel statusLabel;

    @Setter
    private ActionServerWebSocketHandler handler;

    // Paleta de colores MSN Messenger
    private final Color bgColor = new Color(242, 248, 255);        // fondo principal azul muy claro
    private final Color headerColor = new Color(222, 233, 248);    // degradé suave superior
    private final Color inputBgColor = Color.WHITE;
    private final Color buttonColor = new Color(233, 240, 248);
    private final Color buttonBorderColor = new Color(188, 206, 230);
    private final Color statusOnlineColor = new Color(76, 175, 80);

    public ServerGUI() {
        initComponents();
    }

    private void initComponents() {
        setTitle("Servidor WebSocket - Prog. III");
        setDefaultCloseOperation(EXIT_ON_CLOSE);
        setSize(520, 620);
        setLocationRelativeTo(null);
        setLayout(new BorderLayout());

        // --- Barra superior (nombre y estado) ---
        JPanel headerPanel = new JPanel(new BorderLayout());
        headerPanel.setBackground(headerColor);
        headerPanel.setBorder(BorderFactory.createCompoundBorder(
                BorderFactory.createMatteBorder(1, 1, 0, 1, new Color(166, 186, 213)),
                new EmptyBorder(10, 15, 10, 15)
        ));

        JLabel nameLabel = new JLabel("Servidor (broadcast)");
        nameLabel.setFont(new Font("Segoe UI", Font.BOLD, 14));
        nameLabel.setForeground(new Color(30, 60, 100));
        headerPanel.add(nameLabel, BorderLayout.WEST);

        statusLabel = new JLabel("● En línea");
        statusLabel.setFont(new Font("Segoe UI", Font.PLAIN, 12));
        statusLabel.setForeground(new Color(80, 80, 80));
        headerPanel.add(statusLabel, BorderLayout.EAST);

        add(headerPanel, BorderLayout.NORTH);

        // --- Área de mensajes ---
        chatArea = new JTextArea();
        chatArea.setEditable(false);
        chatArea.setFont(new Font("Segoe UI", Font.PLAIN, 13));
        chatArea.setBackground(bgColor);
        chatArea.setLineWrap(true);
        chatArea.setWrapStyleWord(true);
        JScrollPane scrollPane = new JScrollPane(chatArea);
        scrollPane.setBorder(BorderFactory.createMatteBorder(0, 1, 0, 1, new Color(166, 186, 213)));
        scrollPane.getViewport().setBackground(bgColor);
        add(scrollPane, BorderLayout.CENTER);

        // --- Panel inferior (entrada y botón) ---
        JPanel bottomPanel = new JPanel(new BorderLayout(8, 0));
        bottomPanel.setBackground(new Color(242, 242, 242));
        bottomPanel.setBorder(BorderFactory.createCompoundBorder(
                BorderFactory.createMatteBorder(1, 1, 1, 1, new Color(166, 186, 213)),
                new EmptyBorder(10, 12, 10, 12)
        ));

        inputField = new JTextField();
        inputField.setFont(new Font("Segoe UI", Font.PLAIN, 13));
        inputField.setBorder(BorderFactory.createCompoundBorder(
                new LineBorder(new Color(180, 180, 180), 1, true),
                BorderFactory.createEmptyBorder(6, 8, 6, 8)
        ));
        // Enviar con Enter
        inputField.addKeyListener(new KeyAdapter() {
            @Override
            public void keyPressed(KeyEvent e) {
                if (e.getKeyCode() == KeyEvent.VK_ENTER) {
                    sendMessageFromServer();
                }
            }
        });

        sendButton = new JButton("Enviar");
        sendButton.setFont(new Font("Segoe UI", Font.BOLD, 12));
        sendButton.setBackground(buttonColor);
        sendButton.setForeground(new Color(50, 50, 50));
        sendButton.setBorder(BorderFactory.createCompoundBorder(
                new LineBorder(buttonBorderColor, 1, true),
                new EmptyBorder(6, 18, 6, 18)
        ));
        sendButton.setFocusPainted(false);
        sendButton.setCursor(Cursor.getPredefinedCursor(Cursor.HAND_CURSOR));
        sendButton.addActionListener(e -> sendMessageFromServer());

        bottomPanel.add(inputField, BorderLayout.CENTER);
        bottomPanel.add(sendButton, BorderLayout.EAST);
        add(bottomPanel, BorderLayout.SOUTH);

        appendMessage("Sistema", "Servidor iniciado. Esperando clientes...");
    }

    private void sendMessageFromServer() {
        String text = inputField.getText().trim();
        if (text.isEmpty() || handler == null) return;

        appendMessage("Server", text);
        inputField.setText("");
        handler.broadcastFromServer(text);
    }

    /**
     * Agrega un mensaje al área de chat con formato clásico:
     * [hora] Remitente: texto
     */
    public void appendMessage(String sender, String message) {
        SwingUtilities.invokeLater(() -> {
            String time = LocalTime.now().format(DateTimeFormatter.ofPattern("HH:mm"));
            String formatted = String.format("[%s] %s: %s\n", time, sender, message);
            chatArea.append(formatted);
            chatArea.setCaretPosition(chatArea.getDocument().getLength());
        });
    }

    public void updateClientCount(int count) {
        SwingUtilities.invokeLater(() -> {
            statusLabel.setText("● " + count + " cliente(s) conectado(s)");
        });
    }
}