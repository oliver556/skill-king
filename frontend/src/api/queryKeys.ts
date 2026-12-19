const skills = {
  all: ["skills"] as const,
  lists: () => [...skills.all, "list"] as const,
  list: (view: string) => [...skills.lists(), view] as const,
  details: () => [...skills.all, "detail"] as const,
  detail: (id: string) => [...skills.details(), id] as const,
};

const overview = {
  all: ["overview"] as const,
};

const plans = {
  all: ["plans"] as const,
  details: () => [...plans.all, "detail"] as const,
  detail: (id: string) => [...plans.details(), id] as const,
};

const operations = {
  all: ["operations"] as const,
  lists: () => [...operations.all, "list"] as const,
  details: () => [...operations.all, "detail"] as const,
  detail: (id: string) => [...operations.details(), id] as const,
};

const tools = {
  all: ["tools"] as const,
  lists: () => [...tools.all, "list"] as const,
  detail: (id: string) => [...tools.all, "detail", id] as const,
  settings: () => [...tools.all, "settings"] as const,
};

const toolOperations = {
  all: ["tool-operations"] as const,
  detail: (id: string) => [...toolOperations.all, "detail", id] as const,
};

const clients = {
  all: ["clients"] as const,
  list: () => [...clients.all, "list"] as const,
};

const logs = {
  all: ["logs"] as const,
  application: () => [...logs.all, "application"] as const,
  operations: () => [...logs.all, "operations"] as const,
};

const marketplace = {
  all: ["marketplace"] as const,
  skills: () => [...marketplace.all, "skills"] as const,
  page: (query: string) => query ? [...marketplace.skills(), "page", "search", query] as const : [...marketplace.skills(), "page", "popular"] as const,
  detail: (id: string) => [...marketplace.skills(), "detail", id] as const,
};

const plugins = {
  all: ["plugins"] as const,
  list: () => [...plugins.all, "list"] as const,
  details: () => [...plugins.all, "detail"] as const,
  detail: (id: string) => [...plugins.details(), id] as const,
  operations: () => [...plugins.all, "operations"] as const,
};

const mcp = {
  all: ["mcp"] as const,
  list: () => [...mcp.all, "servers"] as const,
  details: () => [...mcp.all, "detail"] as const,
  detail: (id: string) => [...mcp.details(), id] as const,
  secrets: () => [...mcp.all, "secrets"] as const,
};

const settings = {
  all: ["settings"] as const,
  detail: () => [...settings.all, "detail"] as const,
};

const doctor = {
  all: ["doctor"] as const,
  report: () => [...doctor.all, "report"] as const,
};

const health = {
  all: ["health"] as const,
};

export const queryKeys = { skills, overview, plans, operations, tools, toolOperations, clients, logs, marketplace, plugins, mcp, settings, doctor, health } as const;
