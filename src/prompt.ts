import path from 'node:path';
import pc from 'picocolors';
import { persistTargetedRuleArtifacts } from './promptPersistence.js';
import { runTargetedRuleWorkflow } from './targetedRuleGenerator.js';
import type { PromptCommandOptions, TargetedRuleGenerationResult } from './types.js';

export async function promptCommand(options: PromptCommandOptions): Promise<TargetedRuleGenerationResult> {
  const result = await runTargetedRuleWorkflow(options);

  if (result.dryRun) {
    console.log(pc.green('\nDry-run complete. Review the plan above and rerun without --dry-run to generate the rule.'));
    return result;
  }

  if (!result.ruleContent) {
    throw new Error('Targeted rule generation completed without producing content.');
  }

  const artifacts = await persistTargetedRuleArtifacts(result, options);
  const resolvedTargetPath = artifacts.updatedExistingRulePath ?? artifacts.generatedRulePath;
  result.targetFilePath = path.relative(process.cwd(), resolvedTargetPath);

  console.log(pc.green('\n✅ Targeted rule generated successfully.'));
  console.log(pc.gray(`Mode: ${result.mode}`));
  console.log(pc.gray(`Input tokens: ${result.inputTokens ?? 'unknown'}`));
  console.log(pc.gray(`Output tokens: ${result.outputTokens ?? 'unknown'}`));
  if (result.costUsd !== undefined) {
    console.log(pc.gray(`Approximate cost: $${result.costUsd.toFixed(4)}`));
  }
  console.log(pc.gray(`Artifacts saved under: ${artifacts.promptDirectory}`));
  if (artifacts.updatedExistingRulePath) {
    console.log(pc.gray(`Updated rule at: ${artifacts.updatedExistingRulePath}`));
  } else {
    console.log(pc.gray(`Generated rule at: ${artifacts.generatedRulePath}`));
  }
  if (result.seedGuidance) {
    console.log(pc.gray(`Seed guidance applied: ${result.seedGuidance.id}`));
  }
  if (result.critique) {
    console.log(pc.gray(`Critique outcome: ${result.critique.outcome}`));
    if (result.critique.issues.length) {
      const topIssue = result.critique.issues[0];
      console.log(pc.gray(`Top critique note: [${topIssue.severity}] ${topIssue.message}`));
    }
  }

  return result;
}


