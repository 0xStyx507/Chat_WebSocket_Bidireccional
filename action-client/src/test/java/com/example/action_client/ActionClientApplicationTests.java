package com.example.action_client;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.condition.EnabledIf;
import org.springframework.boot.test.context.SpringBootTest;

@SpringBootTest
@EnabledIf("hasDisplay")
class ActionClientApplicationTests {

	static boolean hasDisplay() {
		return !java.awt.GraphicsEnvironment.isHeadless();
	}

	@Test
	void contextLoads() {
	}

}
