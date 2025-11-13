import { Command } from 'commander';
import path from 'node:path';
import pc from 'picocolors';
import { registerSpec, type SpecDocumentType } from './specRegistry.js';

export async function handleSpecsCommand(args: string[]): Promise<void> {
  const [subcommand] = args;
  if (subcommand !== 'register') {
    throw new Error(
      `Unknown specs command "${subcommand ?? ''}". Currently supported: "register".`,
    );
  }

  await runRegisterCommand(args.slice(1));
}

async function runRegisterCommand(args: string[]): Promise<void> {
  const program = new Command();

  program
    .name('rulefy specs register')
    .description('Register a specification document for targeted rule generation')
    .argument('<specPath>', 'Path to the specification document (JSON or Markdown)')
    .option('--id <id>', 'Identifier to register the spec under (defaults to filename)')
    .option('--title <title>', 'Human-readable title for the spec')
    .option('--description <text>', 'Short description of the spec')
    .option('--tags <tags...>', 'Tags to associate with the spec (space or comma separated)')
    .option('--output <dir>', 'Directory to store spec registry data', 'rulefy_specs')
    .option(
      '--doc-type <type>',
      'Document type (docsearch-json|markdown). Inferred from extension when omitted.',
    )
    .option('--metadata <pairs...>', 'Additional metadata entries (key=value)')
    .option('--force', 'Overwrite existing registration if present', false);

  program.parse(args, { from: 'user' });

  const options = program.opts<{
    id?: string;
    title?: string;
    description?: string;
    tags?: string[];
    output?: string;
    docType?: SpecDocumentType;
    metadata?: string[];
    force?: boolean;
  }>();
  const [specPath] = program.processedArgs as [string];

  if (!specPath) {
    throw new Error('A specification path is required.');
  }

  const resolvedSpecPath = path.resolve(specPath);
  const specId = options.id ?? deriveDefaultId(resolvedSpecPath);
  const tags = parseTags(options.tags);
  const metadata = options.metadata ? parseMetadata(options.metadata) : undefined;

  const manifest = await registerSpec({
    id: specId,
    sourcePath: resolvedSpecPath,
    outputRoot: options.output ? path.resolve(options.output) : undefined,
    title: options.title,
    description: options.description,
    tags,
    docType: options.docType,
    metadata,
    force: options.force ?? false,
  });

  console.log(pc.green('\nSpecification registration complete.'));
  console.log(pc.gray(`Manifest: ${path.join(manifest.id, 'manifest.json')}`));
}

function deriveDefaultId(specPath: string): string {
  const base = path.basename(specPath);
  const withoutExt = base.includes('.') ? base.slice(0, base.lastIndexOf('.')) : base;
  return withoutExt.toLowerCase().replace(/[^a-z0-9-_]+/g, '-');
}

function parseTags(values?: string[]): string[] | undefined {
  if (!values?.length) return undefined;
  const normalized = values
    .flatMap(value => value.split(','))
    .map(value => value.trim())
    .filter(Boolean);
  if (!normalized.length) return undefined;
  return Array.from(new Set(normalized));
}

function parseMetadata(pairs: string[]): Record<string, string> {
  const metadata: Record<string, string> = {};
  for (const pair of pairs) {
    const [key, ...rest] = pair.split('=');
    if (!key || !rest.length) continue;
    metadata[key.trim()] = rest.join('=').trim();
  }
  return metadata;
}


