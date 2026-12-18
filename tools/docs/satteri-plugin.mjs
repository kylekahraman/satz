import { readFileSync } from 'node:fs';

const manifest = readFileSync(new URL('../../typst.toml', import.meta.url), 'utf8');
const version = manifest.match(/^version = "([^"]+)"/m)?.[1];
if (!version) throw new Error('Cannot read version from typst.toml');

function replaceVersion(value) {
  return value.replaceAll('{{version}}', version);
}

export const satzDocs = {
  name: 'satz-docs',
  text(node, ctx) {
    if (node.value.includes('{{version}}')) {
      ctx.setProperty(node, 'value', replaceVersion(node.value));
    }
  },
  inlineCode(node, ctx) {
    if (node.value.includes('{{version}}')) {
      ctx.setProperty(node, 'value', replaceVersion(node.value));
    }
  },
  code(node, ctx) {
    if (node.value.includes('{{version}}')) {
      ctx.setProperty(node, 'value', replaceVersion(node.value));
    }
  },
  paragraph(node, ctx) {
    if (ctx.textContent(node).trim() === '{{version-footer}}') {
      ctx.replaceNode(node, {
        raw: `Use \`@preview/satz:${version}\` for the published package. The [development guide](/satz/guides/development/) covers unreleased features.`,
      });
    }
  },
};
