import {
  Tree,
  addProjectConfiguration,
  formatFiles,
  generateFiles,
  joinPathFragments,
  names,
  type ProjectConfiguration,
} from '@nx/devkit';

interface AdapterSchema {
  port: string;
  provider: string;
}

export default async function adapterGenerator(tree: Tree, options: AdapterSchema) {
  const port = names(options.port).fileName;
  const provider = names(options.provider).fileName;
  // Go package identifiers cannot contain hyphens — derive a valid one (stripe-hosted -> stripehosted).
  const pkg = provider.replace(/[^a-z0-9]/g, '');
  const name = `adapter-${port}-${provider}`;
  const projectRoot = `libs/adapters/${port}/${provider}`;

  const project: ProjectConfiguration = {
    root: projectRoot,
    name,
    projectType: 'library',
    sourceRoot: projectRoot,
    // type:adapter — the boundary rules forbid importing any domain/application code.
    tags: [`scope:${port}`, 'type:adapter', 'lang:go'],
    targets: {
      build: { executor: 'nx:run-commands', cache: true, options: { command: 'go build ./...', cwd: projectRoot } },
      test: { executor: 'nx:run-commands', cache: true, options: { command: 'go test ./...', cwd: projectRoot } },
      lint: { executor: 'nx:run-commands', cache: true, options: { command: 'go vet ./...', cwd: projectRoot } },
    },
  };
  addProjectConfiguration(tree, name, project);

  generateFiles(tree, joinPathFragments(__dirname, 'files'), projectRoot, {
    port,
    provider,
    pkg,
    name,
    tmpl: '',
  });

  const goWork = 'go.work';
  if (tree.exists(goWork)) {
    const content = tree.read(goWork, 'utf-8') ?? '';
    if (!content.includes(`./libs/adapters/${port}/${provider}`)) {
      tree.write(goWork, content.replace(/use\s*\(/, (m) => `${m}\n\t./libs/adapters/${port}/${provider}`));
    }
  }

  await formatFiles(tree);

  return () => {
    // eslint-disable-next-line no-console
    console.log(`\n✔ adapter "${name}" created (scope:${port}, type:adapter, lang:go). It may import ONLY ports + util.\n`);
  };
}
