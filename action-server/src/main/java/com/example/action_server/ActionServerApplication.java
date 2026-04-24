package com.example.action_server;

import com.example.action_server.gui.ServerGUI;
import com.example.action_server.handler.ActionServerWebSocketHandler;
import org.springframework.boot.CommandLineRunner;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;

import javax.swing.*;

@SpringBootApplication
public class ActionServerApplication {

	private final ServerGUI serverGUI;
	private final ActionServerWebSocketHandler handler;

	public ActionServerApplication(ServerGUI serverGUI, ActionServerWebSocketHandler handler) {
		this.serverGUI = serverGUI;
		this.handler = handler;
	}

	public static void main(String[] args) {
		// Forzar que la JVM no se ejecute en modo headless
		System.setProperty("java.awt.headless", "false");

		// También forzar en Spring Boot
		SpringApplication app = new SpringApplication(ActionServerApplication.class);
		app.setHeadless(false); // <-- Esto evita que Spring lo vuelva a activar
		app.run(args);
	}

	@Bean
	public CommandLineRunner startGUI() {
		return args -> {
			handler.setGui(serverGUI);
			serverGUI.setHandler(handler);
			SwingUtilities.invokeLater(() -> serverGUI.setVisible(true));
		};
	}
}