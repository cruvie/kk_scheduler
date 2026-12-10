# kk_scheduler UI

The web client for kk_scheduler: a **Nuxt 4** single-page app (SSR disabled) using
Vue 3 and [Nuxt UI](https://ui.nuxt.com/), whose developer toolchain is unified
by [Vite+](https://viteplus.dev/).

Nuxt owns the framework (routing, layout, data flow, `nuxt.config.ts`); Vite+ owns
the everyday workflow — formatting, linting, type checks, the `vp` command entry
point, and the shared Vite runtime. The two are complementary, not alternatives.

## Setup

```shell
vp install      # or: npm install
```

## Development

```shell
just dev        # Nuxt dev server (nuxt dev)
just build      # Nuxt production build (nuxt build)
just check      # vp check: format + lint + type check
just lint       # vp lint (Oxlint)
just fmt        # vp fmt (Oxfmt)
```

Directly:

```shell
vp run dev      # run the Nuxt dev script through Vite+
vp check        # Vite+ static checks
vp lint         # Vite+ lint
vp fmt          # Vite+ format
```

`vite.config.ts` holds only the Vite+ toolchain settings (`staged`, `fmt`,
`lint`); the Nuxt framework config stays in `nuxt.config.ts`.

## Layout

```text
src_ui/
├── nuxt.config.ts     # Nuxt framework config
├── vite.config.ts     # Vite+ toolchain config (fmt / lint / staged)
├── app/               # Nuxt app: pages, layouts, components, utils
├── gen/               # generated protocol TypeScript (buf)
└── public/            # static assets
```
