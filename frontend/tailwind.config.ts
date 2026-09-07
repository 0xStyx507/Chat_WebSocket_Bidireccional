import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#172033",
        paper: "#f6f3ed",
        coral: "#f26b5b",
        moss: "#53715c",
      },
    },
  },
  plugins: [],
};

export default config;
