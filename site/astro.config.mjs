import { defineConfig, passthroughImageService } from 'astro/config';
import starlight from '@astrojs/starlight';

const docsBase = process.env.DOCS_BASE ?? '/spec-bbq';

export default defineConfig({
  site: 'https://averyfreeman.github.io',
  base: docsBase,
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
      favicon: '/favicon.svg',
      head: [
        { tag: 'link', attrs: { rel: 'icon', type: 'image/png', href: `${docsBase}/favicon-96x96.png`, sizes: '96x96' } },
        { tag: 'link', attrs: { rel: 'shortcut icon', href: `${docsBase}/favicon.ico` } },
        { tag: 'link', attrs: { rel: 'apple-touch-icon', sizes: '180x180', href: `${docsBase}/apple-touch-icon.png` } },
        { tag: 'link', attrs: { rel: 'manifest', href: `${docsBase}/manifest.json` } },
        { tag: 'meta', attrs: { name: 'theme-color', content: '#E05A47' } },
      ],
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
