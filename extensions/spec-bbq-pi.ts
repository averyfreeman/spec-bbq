interface PiCommandContext {
  ui: {
    notify(message: string, level?: "info" | "warning" | "error"): void;
  };
}

interface PiExtensionAPI {
  registerCommand(
    name: string,
    options: {
      description: string;
      handler: (args: string, ctx: PiCommandContext) => Promise<void> | void;
    },
  ): void;
}

export default function (pi: PiExtensionAPI) {
  pi.registerCommand("bbq-info", {
    description: "Show Spec BBQ plugin status, lifecycle shortcuts, and MCP setup",
    handler: async (_args, ctx) => {
      ctx.ui.notify(
        "Spec BBQ (v0.7.0) active: 18 lifecycle skills loaded. Shortcuts: bbq discover | bbq ideate | bbq ship | bbq revise | bbq fix. Register MCP with: pi mcp add spec-bbq --cwd <plugin-root> -- go run <plugin-root>/cmd/spec-bbq --plugin-root <plugin-root>",
        "info",
      );
    },
  });
}
