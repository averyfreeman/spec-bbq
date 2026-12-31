import { defineConfig, passthroughImageService } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://averyfreeman.github.io',
  base: process.env.DOCS_BASE ?? '/spec-bbq',
  image: {
    service: passthroughImageService(),
  },
  integrations: [
    starlight({
      title: 'Spec BBQ',
      description:
        'Unified multi-harness developer lifecycle plugin combining GitHub Spec Kit, Matt Pocock engineering skills, and Superpowers TDD.',
      logo: {
        src: './src/assets/logo.svg',
      },
      customCss: ['./src/styles/custom.css'],
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/averyfreeman/spec-bbq',
        },
      ],
      sidebar: [
        {
          label: 'Guides',
          items: [
            { label: 'Getting Started', slug: 'guides/getting-started' },
            { label: '6-Phase Lifecycle', slug: 'guides/six-phase-lifecycle' },
            { label: 'BBQ Shortcuts', slug: 'guides/bbq-shortcuts' },
            { label: 'Companion Plugins', slug: 'guides/companion-plugins' },
          ],
        },
        {
          label: 'Architecture',
          items: [
            { label: 'Component Blueprint', slug: 'architecture/blueprint' },
            { label: 'Upstream Pins & Submodules', slug: 'architecture/upstream-pins' },
          ],
        },
        {
          label: 'Reference',
          items: [
            { label: 'Skills Reference (17)', slug: 'reference/skills' },
            { label: 'Go MCP Server', slug: 'reference/mcp-server' },
          ],
        },
      ],
    }),
  ],
});
