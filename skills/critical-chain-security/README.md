# Critical Chain Security Agent Skill

![Critical Chain Security agent skill: Findings + Primitives, Chain Composition, Critical Validation](.github/readme-banner.svg)

Authorized security review workflow that composes findings into attack chains and validates critical impact, structured as 18 reference pages for AI coding agents. Scripts will be added as they are developed or contributed.

## Scope

This skill covers target screening, novelty and design-intent checks, baseline scans, attacker capabilities, chain composition, end-to-end validation, proof harnesses, affected version ranges, CVSS 4.0 scoring, private reports and research disclosures. Every scanner, build, harness, stand-in and browser tool runs inside a VM guest.

## Skill Contents

| Step | Reference | Covers |
| --- | --- | --- |
| 1. Authority and containment | [Safe authority boundaries](references/safe-authority-boundaries.md) | Authorization, the VM guest requirement, the helpers that can run on the host, and limits on evidence claims; read before every task |
| 2. Novelty and design intent | [Novelty check](references/novelty-check.md) | A side-by-side screen of candidate targets; advisories, issues, discussions, release notes, documentation and commits checked before any lab; design-intent, novelty and visibility verdicts |
| 3. Baseline scan | [Codex Security baseline](references/codex-security-baseline.md) | Planning Codex Security Standard or Deep scans inside the VM guest and handing their artifacts to chain analysis unchanged |
| 4. Primitive ledger | [Primitive ledger](references/primitive-ledger.md) | Each finding as capabilities, preconditions, effects, context, confidence and evidence, plus deployment conditions for trusted components |
| 5. Composition | [Chain composition](references/chain-composition.md) | Graph search for single-step, multistep and conditional paths, rejecting context conflicts and invented links |
| 6. Validation | [Chain validation](references/chain-validation.md) | A table with the evidence for each transition, synthetic stand-ins, reporting limited to critical chains, and the report contents |
| 7. Lab and proof | [Lab phases](references/lab-phases.md), [Proof harness standard](references/proof-harness-standard.md), [Stand-in components](references/stand-in-components.md) | Phase order inside the VM guest with network states; result block, exit codes, controls, assertions, build digests, transcripts, repeated trials, fixed-release checks and hidden processes for every verifier; loopback stand-ins for third-party components, whose transitions count as unproven |
| 8. Affected range | [Affected version range](references/affected-version-range.md) | Signatures across releases, branches and commits, and judging code that moved between versions |
| 9. Reporting | [Reporting](references/reporting/INDEX.md) | CVSS 4.0 scoring with alternatives, severity cards, the private report, the vendor's response and the research disclosure |
| Optional | [Interceptor adapter](references/interceptor-vm-adapter.md) | Planning browser evidence inside a VM guest with an isolated profile |

| Tool | What it does |
| --- | --- |
| `scripts/compose_chains.py` | Reads a reviewed ledger and writes the candidate chains, the same ones for the same ledger, marks conditional chains and holds back critical ones whose conditions lack evidence. |
| `scripts/novelty_check.py` | Screens candidate targets side by side, and writes a dated novelty receipt: an offline plan and documentation scan, or read-only GitHub queries on request, then validates the judgments. |
| `scripts/source_permalinks.py` | Turns the ledger's `path:start-end` evidence into commit-pinned links and checks every range in a local tree. |
| `scripts/range_check.py` | Compares exported version trees against vulnerable and fixed code signatures. |
| `scripts/proof_harness.py` | A standard-library harness library for verifiers, with repeated trials, hidden bounded commands, redacted transcripts and loopback stand-ins, plus a checker for any result block and a vulnerable-against-fixed comparison. |
| `scripts/calculate_severity.py` | Writes CVSS 4.0 receipts naming every Base selection, for one vector or a severity case with alternatives, scored by your pinned checkout of FIRST's calculator. |
| `scripts/render_cvss_card.py` | Renders a 1280 x 480 severity card and alt text from a verified receipt, with an optional headless PNG capture. |
| `assets/` | Ledger schema and two examples, a novelty receipt, a severity case, range signatures, a card spec, a stand-in spec, the card, verifier, report, vendor-response and `RESEARCH_DISCLOSURE.md` templates |
| `evals/` | Eleven activation cases and thirteen task cases with scoring instructions |

**Dependencies:** a VM such as [OpenVMM](https://github.com/microsoft/openvmm), [Codex Security](https://github.com/openai/codex-security) for baseline scans, FIRST's [CVSS 4.0 calculator](https://github.com/FIRSTdotorg/cvss-v4-calculator) for scoring, and [Interceptor](https://github.com/Hacker-Valley-Media/Interceptor) for optional browser evidence. Each is installed separately.

The scripts run on Python 3.12 or later with its standard library, as the [script command reference](references/script-command-reference.md) describes.

## Example Queries

- "Which of these three projects in my scope should I audit first?"
- "Before I build a lab, has this behavior already been reported, or is it documented as intended?"
- "Can these two findings chain, or do their tenant and deployment contexts conflict?"
- "Write a verifier for this transition that meets the proof harness standard, and check it against the fixed release."
- "Draft the private vulnerability report for this validated chain."
- "The fix shipped; draft the research disclosure."

The skill loads automatically when a request matches its scope. It can also be called by name: `/critical-chain-security` in Claude Code, `$critical-chain-security` in Codex.

## Installation

### Installation with npx

**Requirements:** [Node.js](https://nodejs.org/en/download) 22.20 or later, and [Git](https://git-scm.com/downloads).

```sh
npx skills add LevyBytes/AI-SKILL-critical-chain-security
```

The [skills CLI](https://github.com/vercel-labs/skills) prompts for the agents and for project or account installation. It sends anonymous usage data to [skills.sh](https://www.skills.sh/). Set `DISABLE_TELEMETRY=1` to disable this.

### Shared Installation

One copy of the skill is stored in a central folder and linked into each agent's skills folder, so all agents and projects use the same copy.

Links also enable and disable skills on demand, so context is optimized for each task. Agents load the name and description of every linked skill into context; linking the skills a task needs keeps that context focused.

- **Enable:** link the skill into an agent's skills folder. In Claude Code and Codex, a link in a project's `.claude/skills` or `.agents/skills` folder enables it for that project.
- **Disable:** remove the link. The skill stays in the central folder, ready to be linked again.

The examples use `D:\SKILLS` on Windows and `~/SKILLS` on Linux, stored in the environment variable `$env:SKILLS` (`$SKILLS` on Linux). Any folder and variable name can be used.

A scripted installation is available from my [skill-drafting](https://github.com/LevyBytes/AI-skill-drafting) skill, which holds agent skills to a higher standard than the [Agent Skills specification](https://agentskills.io/specification) and links one copy to all your agents to save storage space and share improvements. One command saves the variable, creates the folders, clones the skill and links it into `~/.claude/skills` and `~/.agents/skills`. A second command links it for Google Antigravity. `--skills-root` sets the folder and `--variable` sets the variable name.

<details>
<summary>Windows directions - expand for commands</summary>

#### Scripted Installation

**Requirements:** Python 3.12 or later, and Git.

1. Download [`install_skill.py`](https://github.com/LevyBytes/AI-skill-drafting/blob/HEAD/scripts/install_skill.py):

   ```powershell
   Invoke-WebRequest -UseBasicParsing -Uri "https://raw.githubusercontent.com/LevyBytes/AI-skill-drafting/HEAD/scripts/install_skill.py" -OutFile install_skill.py
   ```

2. Preview the plan:

   ```powershell
   python install_skill.py --repository https://github.com/LevyBytes/AI-SKILL-critical-chain-security --skills-root "D:\SKILLS" --variable SKILLS
   ```

3. Install the skill:

   ```powershell
   python install_skill.py --repository https://github.com/LevyBytes/AI-SKILL-critical-chain-security --skills-root "D:\SKILLS" --variable SKILLS --apply
   ```

4. Link the skill for Google Antigravity:

   ```powershell
   python install_skill.py --repository https://github.com/LevyBytes/AI-SKILL-critical-chain-security --skills-root "D:\SKILLS" --variable SKILLS --into "$HOME\.gemini\config\skills" --apply
   ```

5. Open a new terminal to load `SKILLS`.

#### Manual Installation

**Requirements:** Git.

1. Save `SKILLS` for the Windows account:

   ```powershell
   setx SKILLS "D:\SKILLS"
   ```

2. Set `SKILLS` in the current terminal:

   ```powershell
   $env:SKILLS = "D:\SKILLS"
   ```

3. Create the `SKILLS` folder:

   ```powershell
   New-Item -ItemType Directory -Force -Path $env:SKILLS
   ```

4. Clone the skill:

   ```powershell
   git clone https://github.com/LevyBytes/AI-SKILL-critical-chain-security "$env:SKILLS\critical-chain-security"
   ```

5. Create the Claude Code skills folder:

   ```powershell
   New-Item -ItemType Directory -Force -Path "$HOME\.claude\skills"
   ```

6. Link the skill for Claude Code:

   ```powershell
   New-Item -ItemType Junction -Path "$HOME\.claude\skills\critical-chain-security" -Target "$env:SKILLS\critical-chain-security"
   ```

7. Create the skills folder shared by the other agents:

   ```powershell
   New-Item -ItemType Directory -Force -Path "$HOME\.agents\skills"
   ```

8. Link the skill for the other agents:

   ```powershell
   New-Item -ItemType Junction -Path "$HOME\.agents\skills\critical-chain-security" -Target "$env:SKILLS\critical-chain-security"
   ```

9. Create the Google Antigravity skills folder:

   ```powershell
   New-Item -ItemType Directory -Force -Path "$HOME\.gemini\config\skills"
   ```

10. Link the skill for Google Antigravity:

    ```powershell
    New-Item -ItemType Junction -Path "$HOME\.gemini\config\skills\critical-chain-security" -Target "$env:SKILLS\critical-chain-security"
    ```

#### Enabling and Disabling the Skill

- Disable the skill in Claude Code:

  ```powershell
  (Get-Item "$HOME\.claude\skills\critical-chain-security").Delete()
  ```

- Disable the skill in the other agents:

  ```powershell
  (Get-Item "$HOME\.agents\skills\critical-chain-security").Delete()
  ```

- Disable the skill in Google Antigravity:

  ```powershell
  (Get-Item "$HOME\.gemini\config\skills\critical-chain-security").Delete()
  ```

- Enable the skill again with the link commands in steps 6, 8 and 10 of Manual Installation.

</details>

<details>
<summary>Linux directions - expand for commands</summary>

#### Scripted Installation

**Requirements:** Python 3.12 or later, and Git.

1. Download [`install_skill.py`](https://github.com/LevyBytes/AI-skill-drafting/blob/HEAD/scripts/install_skill.py):

   ```sh
   curl -fsSLO https://raw.githubusercontent.com/LevyBytes/AI-skill-drafting/HEAD/scripts/install_skill.py
   ```

2. Preview the plan:

   ```sh
   python3 install_skill.py --repository https://github.com/LevyBytes/AI-SKILL-critical-chain-security --skills-root ~/SKILLS --variable SKILLS
   ```

3. Install the skill:

   ```sh
   python3 install_skill.py --repository https://github.com/LevyBytes/AI-SKILL-critical-chain-security --skills-root ~/SKILLS --variable SKILLS --apply
   ```

4. Link the skill for Google Antigravity:

   ```sh
   python3 install_skill.py --repository https://github.com/LevyBytes/AI-SKILL-critical-chain-security --skills-root ~/SKILLS --variable SKILLS --into ~/.gemini/config/skills --apply
   ```

5. Open a new terminal to load `SKILLS`.

#### Manual Installation

**Requirements:** Git.

1. Save `SKILLS` in `~/.bashrc`:

   ```sh
   echo 'export SKILLS="$HOME/SKILLS"' >> ~/.bashrc
   ```

2. Set `SKILLS` in the current terminal:

   ```sh
   export SKILLS="$HOME/SKILLS"
   ```

3. Create the `SKILLS` folder:

   ```sh
   mkdir -p "$SKILLS"
   ```

4. Clone the skill:

   ```sh
   git clone https://github.com/LevyBytes/AI-SKILL-critical-chain-security "$SKILLS/critical-chain-security"
   ```

5. Create the Claude Code skills folder:

   ```sh
   mkdir -p ~/.claude/skills
   ```

6. Link the skill for Claude Code:

   ```sh
   ln -s "$SKILLS/critical-chain-security" ~/.claude/skills/critical-chain-security
   ```

7. Create the skills folder shared by the other agents:

   ```sh
   mkdir -p ~/.agents/skills
   ```

8. Link the skill for the other agents:

   ```sh
   ln -s "$SKILLS/critical-chain-security" ~/.agents/skills/critical-chain-security
   ```

9. Create the Google Antigravity skills folder:

   ```sh
   mkdir -p ~/.gemini/config/skills
   ```

10. Link the skill for Google Antigravity:

    ```sh
    ln -s "$SKILLS/critical-chain-security" ~/.gemini/config/skills/critical-chain-security
    ```

#### Enabling and Disabling the Skill

- Disable the skill in Claude Code:

  ```sh
  rm ~/.claude/skills/critical-chain-security
  ```

- Disable the skill in the other agents:

  ```sh
  rm ~/.agents/skills/critical-chain-security
  ```

- Disable the skill in Google Antigravity:

  ```sh
  rm ~/.gemini/config/skills/critical-chain-security
  ```

- Enable the skill again with the link commands in steps 6, 8 and 10 of Manual Installation.

</details>

## Supported Agents

| Agent | Skills folder |
| --- | --- |
| [Claude Code](https://code.claude.com/docs/en/skills) | `~/.claude/skills` |
| [Codex](https://developers.openai.com/codex/skills) | `~/.agents/skills` |
| [Google Antigravity](https://antigravity.google/docs/skills) | `~/.gemini/config/skills` |
| [GitHub Copilot](https://docs.github.com/en/copilot/concepts/agents/about-agent-skills) | `~/.agents/skills` |
| [Grok Build](https://docs.grok.com/build/agents-window/skills) (formerly Cursor) | `~/.agents/skills` |
| [Pi](https://pi.dev/docs/latest/skills) | `~/.agents/skills` |
| [DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness/blob/HEAD/packages/skill/skill-filesystem/README.md) | `~/.agents/skills` |

## Skill Conformance

This skill meets the [Agent Skills specification](https://agentskills.io/specification), the open standard originally developed by Anthropic, and exceeds its format requirements.

## Contributing

Pull requests are accepted from approved contributors. Open an issue that describes the proposed change; the maintainer reviews the issue and the GitHub account before approval. See [CONTRIBUTING](.github/CONTRIBUTING.md). This is to deal with the unsolicited advertisements and bot spam that now permeate the GitHub community.

## Sources and License

The evidence, scan, validation and attack-path concepts are adapted from [OpenAI Codex Security](https://github.com/openai/codex-security). [Source provenance](references/source-provenance.md) records the upstream sources, the changes and the licenses. Report errors by opening an issue.

Critical Chain Security Agent Skill is dual-licensed under [MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE), at your option.
Copyright (c) 2026 David Levy (LevyBytes) and the Critical Chain Security Agent Skill contributors. Required notices are in [NOTICE](NOTICE).

This skill is part of my [Agent Kaizen](https://github.com/LevyBytes/agent-kaizen) skill library, which supports my [SAVMI](https://github.com/LevyBytes/agent-kaizen/blob/HEAD/docs/KAIZEN_SYSTEM.md) framework.
