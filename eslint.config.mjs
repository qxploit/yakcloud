import nx from '@nx/eslint-plugin';

/**
 * YakCloud workspace ESLint — the architecture is enforced here.
 *
 * Every project is tagged in its project.json:
 *   scope:<context>  — bounded context / area (identity, wallet, compute, platform, contracts, shared, …)
 *   type:<layer>     — architectural layer (port | util | domain | application | adapter | feature | ui | app)
 *   lang:<language>  — go | ts | rust | python | cpp   (informational; used by tooling)
 *
 * `@nx/enforce-module-boundaries` turns the hexagonal rules into lint errors for all
 * TS/JS code (the experience/edge tier + any TS lib). Go/Rust/Python boundaries are
 * enforced by their own module systems plus the Nx project graph + a tag validator
 * (see tools/). A project's MULTIPLE tags are ANDed: every matching rule must pass.
 */
export default [
  ...nx.configs['flat/base'],
  ...nx.configs['flat/typescript'],
  ...nx.configs['flat/javascript'],
  {
    ignores: ['**/dist', '**/gen', '**/node_modules', '**/.nx', '**/vendor', '**/target'],
  },
  {
    files: ['**/*.ts', '**/*.tsx', '**/*.cts', '**/*.mts', '**/*.js', '**/*.jsx', '**/*.cjs', '**/*.mjs'],
    rules: {
      '@nx/enforce-module-boundaries': [
        'error',
        {
          enforceBuildableLibDependency: true,
          allow: ['^.*/eslint(\\.base)?\\.config\\.[cm]?[jt]s$'],
          depConstraints: [
            // ───── layer (hexagonal) constraints — apply to EVERY project via its type: tag ─────
            { sourceTag: 'type:port', onlyDependOnLibsWithTags: ['type:port'] },
            { sourceTag: 'type:util', onlyDependOnLibsWithTags: ['type:util', 'type:port'] },
            { sourceTag: 'type:domain', onlyDependOnLibsWithTags: ['type:domain', 'type:port', 'type:util'] },
            { sourceTag: 'type:application', onlyDependOnLibsWithTags: ['type:application', 'type:domain', 'type:port', 'type:util'] },
            // adapters implement ports; they must NEVER reach into domain or application logic.
            { sourceTag: 'type:adapter', onlyDependOnLibsWithTags: ['type:port', 'type:util'] },
            { sourceTag: 'type:ui', onlyDependOnLibsWithTags: ['type:ui', 'type:util'] },
            { sourceTag: 'type:feature', onlyDependOnLibsWithTags: ['type:feature', 'type:ui', 'type:port', 'type:util'] },
            // apps are the composition root: they wire adapters to applications via config/DI.
            { sourceTag: 'type:app', onlyDependOnLibsWithTags: ['type:app', 'type:feature', 'type:application', 'type:domain', 'type:adapter', 'type:port', 'type:ui', 'type:util'] },

            // ───── scope (context isolation) constraints for the cross-cutting areas ─────
            { sourceTag: 'scope:contracts', onlyDependOnLibsWithTags: ['scope:contracts'] },
            { sourceTag: 'scope:platform', onlyDependOnLibsWithTags: ['scope:platform', 'scope:contracts'] },
            { sourceTag: 'scope:shared', onlyDependOnLibsWithTags: ['scope:shared', 'scope:platform', 'scope:contracts'] },
            // Per-business-context isolation (scope:<context> may only use itself + shared/platform/contracts)
            // is appended here by the `nx g service` generator as contexts are created.
          ],
        },
      ],
    },
  },
];
