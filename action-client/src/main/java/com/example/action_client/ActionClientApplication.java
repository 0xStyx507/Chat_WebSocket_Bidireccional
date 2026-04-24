package com.example.action_client;

import com.example.action_client.gui.ClientGUI;
import com.example.action_client.handler.ClientWebSocketHandler;
import org.springframework.boot.CommandLineRunner;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;

import javax.swing.*;

@SpringBootApplication
public class ActionClientApplication {

	// 👇 Campos primero
	private final ClientGUI gui;
	private final ClientWebSocketHandler handler;

	// Constructor después
	public ActionClientApplication(ClientGUI gui, ClientWebSocketHandler handler) {
		this.gui = gui;
		this.handler = handler;
	}

	public static void main(String[] args) {
		System.setProperty("java.awt.headless", "false");
		SpringApplication.run(ActionClientApplication.class, args);
	}

	@Bean
	public CommandLineRunner startGUI() {
		return args -> {
			SwingUtilities.invokeLater(() -> {
				gui.setHandler(handler);
				gui.setVisible(true);
			});
		};
	}
}