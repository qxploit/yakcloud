import {
  Tree,
  addProjectConfiguration,
  formatFiles,
  generateFiles,
  joinPathFragments,
  names,
  type ProjectConfiguration,
} from '@nx/devkit';

interface ServiceSchema {
  name: string;
  scope?: string;
  lang?: 'go' | 'rust' | 'python';
}

const GO_TARGETS = (root: string) => ({
  build: { executor: 'nx:run-commands', cache: true, options: { command: 'go build ./...', cwd: root } },
  test: { executor: 'nx:run-commands', cache: true, options: { command: 'go test ./...', cwd: root } },
  lint: { executor: 'nx:run-commands', cache: true, options: { command: 'go vet ./...', cwd: root } },
  serve: { executor: 'nx:run-commands', options: { command: 'go run .', cwd: root } },
});

export default async function serviceGenerator(tree: Tree, options: ServiceSchema) {
  const lang = options.lang ?? 'go';
  if (lang !== 'go') {
    throw new Error(
      `The service generator currently implements lang=go. For "${lang}", add a template set under src/service/files-${lang}/ and a targets map, then extend this switch.`
    );
  }

  const name = names(options.name).fileName;
  const scope = options.scope ?? name;
  const projectRoot = `apps/services/${name}`;

  const project: ProjectConfiguration = {
    root: projectRoot,
    name,
    projectType: 'application',
    sourceRoot: projectRoot,
    tags: [`scope:${scope}`, 'type:app', 'lang:go'],
    targets: GO_TARGETS(projectRoot),
  };
  addProjectConfiguration(tree, name, project);

  generateFiles(tree, joinPathFragments(__dirname, 'files'), projectRoot, { name, scope, tmpl: '' });

  // Register the Go module in the workspace go.work so `go build` resolves it.
  const goWork = 'go.work';
  if (tree.exists(goWork)) {
    const content = tree.read(goWork, 'utf-8') ?? '';
    const useLine = `\t./apps/services/${name}`;
    if (!content.includes(`./apps/services/${name}`)) {
      tree.write(goWork, content.replace(/use\s*\(/, (m) => `${m}\n${useLine}`));
    }
  }

  await formatFiles(tree);

  return () => {
    // eslint-disable-next-line no-console
    console.log(`\n✔ service "${name}" created (scope:${scope}, type:app, lang:go).`);
    // eslint-disable-next-line no-console
    console.log(`  next: nx build ${name}  ·  add a per-scope boundary entry in eslint.config.mjs if it has shared libs.\n`);
  };
}
