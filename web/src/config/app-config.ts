import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "Lead AI",
  version: packageJson.version,
  copyright: `© ${currentYear}, Lead AI.`,
  meta: {
    title: "Lead AI — Your workspace, powered by AI",
    description: "A focused workspace for talking with your AI agents and managing your work.",
  },
};
