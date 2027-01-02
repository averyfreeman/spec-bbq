/**
 * Pi Coder extension shim for the `spec-bbq` developer lifecycle plugin.
 *
 * Registers the `/bbq-info` command so Pi sessions can inspect the active
 * plugin version, companion plugins, shortcut phrases, and MCP registration
 * command without reading skill files into context.
 */

/** Minimal UI notification context supplied by Pi Coder command handlers. */
interface PiCommandContext {
  ui: {
    /** Display a transient status message in the Pi Coder UI. */
    notify(message: string, level?: "info" | "warning" | "error"): void;
  };
}

/** Subset of the Pi Coder extension API used by the Spec BBQ shim. */
interface PiExtensionAPI {
  /**
   * Register a slash command in the host Pi Coder session.
   *
   * @param name Command name without a leading slash.
   * @param options Command description and async/sync handler callback.
   */
  registerCommand(
    name: string,
    options: {
      description: string;
      handler: (args: string, ctx: PiCommandContext) => Promise<void> | void;
    },
  ): void;
}

/**
 * Entry point invoked by Pi Coder when loading the `spec-bbq` extension.
 *
 * @param pi Host Pi extension API used to register `/bbq-info`.
 */
export default function (pi: PiExtensionAPI) {
  pi.registerCommand("bbq-info", {
    description: "Show Spec BBQ plugin status, lifecycle shortcuts, and MCP setup",
    handler: async (_args, ctx) => {
      ctx.ui.notify(
        "Spec BBQ (v0.9.1) active: 17 Markdown lifecycle skills loaded. Companion plugins: task-runner (to-tickets, run-tasks), spit-roast (spit-roast blueprint stage). Shortcuts: bbq discover | bbq ideate | bbq ship | bbq revise | bbq fix. Register MCP with: pi mcp add spec-bbq --cwd <plugin-root> -- go run <plugin-root>/cmd/spec-bbq --plugin-root <plugin-root>",
        "info",
      );
    },
  });
}
