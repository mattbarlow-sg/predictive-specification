import { z } from "zod";

/* ========== Reusable atoms ========== */

export const FacetState = z
  .enum(["planned", "wip", "done", "n/a"])
  .describe("Current maturity of this facet.");

export const Semver = z
  .string()
  .regex(
    /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z-.]+)?(?:\+[0-9A-Za-z-.]+)?$/,
    "Must be a SemVer string like 1.2.3, optionally with pre-release/build.",
  )
  .describe("Semantic version of this catalog or package.");

export const URI = z.string().url().describe("HTTP(S) or other valid URL.");

export const Filepath = z
  .string()
  .min(1)
  .describe("Repository-relative or absolute filesystem path.");

export const Metric = z
  .object({
    name: z.string().min(1).describe("Human-label for the metric (e.g., TTR)."),
    target: z
      .union([z.string(), z.number()])
      .describe("Target threshold or goal (string or number)."),
    unit: z.string().optional().describe("Unit label (ms, %, etc.)."),
    window: z.string().optional().describe("Time window (e.g., 7d)."),
    notes: z.string().optional().describe("Any clarifying notes."),
  })
  .strict()
  .describe("A measurable objective or constraint.");

export const SLO = z
  .object({
    name: z.string().describe("SLO name (e.g., p95 API latency)."),
    target: z.union([z.string(), z.number()]).describe("Target value."),
    notes: z.string().optional().describe("Clarifications or links."),
  })
  .strict()
  .describe("Service Level Objective (reliability/perf).");

export const Timeout = z
  .object({
    where: z.string().describe("Component/edge where timeout applies."),
    ms: z.number().int().min(1).describe("Timeout in milliseconds."),
  })
  .strict()
  .describe("Timeout budget for a dependency or operation.");

export const AlertRule = z
  .object({
    name: z.string().describe("Alert name."),
    rule: z.string().describe("Expression/condition that triggers the alert."),
    severity: z.enum(["info", "warn", "critical"]).optional(),
  })
  .strict()
  .describe("Alert definition consumed by your alerting system.");

export const ADRRef = z
  .object({
    id: z.string().optional().describe("Optional ADR identifier."),
    title: z.string().describe("ADR title."),
    path: Filepath.optional().describe("Path to ADR in repo."),
    url: URI.optional().describe("External link to ADR."),
  })
  .strict()
  .describe("Reference to an Architecture Decision Record.");

/** Shared base for all facets */
export const FacetBase = z
  .object({
    state: FacetState,
    owners: z
      .array(z.string())
      .optional()
      .describe("Owners or team handles for this facet."),
    notes: z.string().optional().describe("Freeform commentary."),
    links: z
      .array(URI)
      .optional()
      .describe("Related primary links (docs, dashboards)."),
    risks: z
      .array(z.string())
      .optional()
      .describe("Known risks or assumptions."),
    extras: z
      .record(z.any())
      .optional()
      .describe("Extensibility hook for org-specific fields."),
  })
  .strict()
  .describe("Common metadata present on every facet.");

/* ========== Facets ========== */

export const DomainIntent = FacetBase.extend({
  problem: z.string().optional().describe("Problem statement / 'why now'."),
  users: z
    .array(z.string())
    .optional()
    .describe("Primary user types or personas."),
  non_goals: z.array(z.string()).optional().describe("Out-of-scope items."),
  success_metrics: z
    .array(Metric)
    .optional()
    .describe("Outcome metrics indicating success."),
  constraints: z.array(z.string()).optional().describe("Hard constraints."),
  adrs: z.array(ADRRef).optional().describe("Relevant ADRs."),
  glossary: z
    .record(z.string())
    .optional()
    .describe("Business terms and concise definitions."),
})
  .strict()
  .describe("Why the project exists and how value is measured.");

export const DataSemantics = FacetBase.extend({
  entities: z
    .array(
      z.union([
        z.string().describe("Entity name."),
        z
          .object({
            name: z.string().describe("Entity name."),
            natural_key: z
              .string()
              .optional()
              .describe("Stable business key (e.g., email)."),
            pii: z.boolean().optional().describe("Contains PII?"),
            retention_days: z
              .number()
              .int()
              .min(0)
              .optional()
              .describe("Retention policy in days."),
            notes: z.string().optional(),
          })
          .strict()
          .describe("Detailed entity descriptor."),
      ]),
    )
    .optional()
    .describe("List of domain entities (strings or descriptors)."),
  storage: z
    .union([
      z.string().describe("Storage technology (e.g., postgres)."),
      z
        .object({
          primary: z.string().optional().describe("System of record."),
          cache: z.string().optional().describe("Cache layer (e.g., redis)."),
          warehouse: z.string().optional().describe("OLAP warehouse."),
        })
        .strict(),
    ])
    .optional()
    .describe("Primary and supporting storage layers."),
  lifecycle: z
    .record(
      z
        .object({
          retention_days: z
            .number()
            .int()
            .min(0)
            .optional()
            .describe("Retention policy for this entity."),
          soft_delete: z
            .boolean()
            .optional()
            .describe("Soft delete (tombstone) enabled?"),
        })
        .strict(),
    )
    .optional()
    .describe("Entity-specific lifecycle rules keyed by entity name."),
  migrations: z
    .array(Filepath)
    .optional()
    .describe("Ordered migration file paths."),
})
  .strict()
  .describe("What exists (entities), how it relates, and how it changes.");

export const TypesContracts = FacetBase.extend({
  languages: z
    .array(z.string())
    .optional()
    .describe("Implementation languages (e.g., typescript)."),
  runtime_schemas: z
    .array(z.enum(["zod", "json_schema", "protobuf", "avro", "custom"]))
    .optional()
    .describe("Runtime validation/IDL technologies."),
  packages: z
    .array(z.string())
    .optional()
    .describe("Published/shared contract packages."),
  versions: z
    .object({
      policy: z
        .string()
        .optional()
        .describe("Versioning policy (e.g., SemVer)."),
      breaking_change_process: z
        .string()
        .optional()
        .describe("How you ship & communicate breakage."),
    })
    .strict()
    .optional()
    .describe("Contract evolution policy."),
})
  .strict()
  .describe("Compile-time and runtime schemas/contracts.");

const HttpRoute = z
  .string()
  .regex(
    /^(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\s+\/\S*$/,
    "Use METHOD /path (e.g., POST /api/tasks).",
  );

export const InterfacesSurfaces = FacetBase.extend({
  http: z
    .object({
      openapi: z
        .union([Filepath, URI])
        .optional()
        .describe("OpenAPI spec path/URL."),
      routes: z.array(HttpRoute).optional().describe("Declared HTTP routes."),
    })
    .strict()
    .optional()
    .describe("HTTP surface: OpenAPI + routes."),
  graphql: z
    .object({
      schema: z
        .union([Filepath, URI])
        .optional()
        .describe("GraphQL schema path/URL."),
    })
    .strict()
    .optional()
    .describe("GraphQL surface."),
  grpc: z
    .object({
      proto_files: z
        .array(Filepath)
        .optional()
        .describe("Paths to .proto files."),
    })
    .strict()
    .optional()
    .describe("gRPC surface."),
  cli: z
    .array(z.string())
    .optional()
    .describe("Commands (e.g., task create|list)."),
  events: z.array(z.string()).optional().describe("Event names or topics."),
  file_formats: z
    .array(z.string())
    .optional()
    .describe("Input/output file formats."),
})
  .strict()
  .describe("Ways clients and systems call into your core.");

export const ExperienceUI = FacetBase.extend({
  journeys: z.array(z.string()).optional().describe("Key user flows/journeys."),
  tokens: z
    .array(z.string())
    .optional()
    .describe("Design tokens used (color, spacing)."),
  a11y: z
    .array(z.string())
    .optional()
    .describe("Accessibility acceptance criteria."),
  component_library: z
    .object({
      package: z
        .string()
        .optional()
        .describe("Name of the UI package (e.g., @acme/ui)."),
      storybook: z
        .union([URI, Filepath])
        .optional()
        .describe("URL or path to Storybook."),
    })
    .strict()
    .optional()
    .describe("Component system metadata."),
})
  .strict()
  .describe("Human experience and concrete interface elements.");

export const IntegrationOrchestration = FacetBase.extend({
  adapters: z
    .array(z.string())
    .optional()
    .describe("Named integrations/adapters."),
  workflows: z
    .array(z.string())
    .optional()
    .describe("Workflow/DAG identifiers or docs."),
  idempotency: z
    .object({
      strategy: z
        .string()
        .optional()
        .describe("Idempotency strategy (e.g., request-id+hash)."),
    })
    .strict()
    .optional()
    .describe("How duplicates are detected/handled."),
})
  .strict()
  .describe("Glue code and coordination across systems.");

export const QualityEvidence = FacetBase.extend({
  tests: z
    .object({
      unit: z.boolean().optional().describe("Unit tests present?"),
      integration: z
        .boolean()
        .optional()
        .describe("Integration tests present?"),
      e2e: z.boolean().optional().describe("End-to-end tests present?"),
      property: z.boolean().optional().describe("Property/fuzz tests present?"),
    })
    .strict()
    .optional()
    .describe("Test pyramid presence map."),
  datasets: z.array(Filepath).optional().describe("Fixture/golden datasets."),
  goldens: z.array(Filepath).optional().describe("Golden-output files."),
  coverage_threshold: z
    .number()
    .min(0)
    .max(100)
    .optional()
    .describe("Global coverage threshold (0–100)."),
})
  .strict()
  .describe("Evidence that the system behaves correctly.");

export const ReliabilityPerformance = FacetBase.extend({
  slos: z.array(SLO).optional().describe("Reliability/performance objectives."),
  timeouts: z.array(Timeout).optional().describe("Timeout budgets."),
  load: z
    .object({
      baseline_rps: z
        .number()
        .min(0)
        .optional()
        .describe("Nominal RPS expectation."),
      concurrency: z
        .number()
        .int()
        .min(0)
        .optional()
        .describe("Expected concurrency."),
    })
    .strict()
    .optional()
    .describe("Load profile assumptions."),
})
  .strict()
  .describe("Behavior under load/failure, constraints and budgets.");

export const SecuritySafety = FacetBase.extend({
  authz: z
    .enum(["RBAC", "ABAC", "ReBAC", "custom"])
    .optional()
    .describe("Primary authorization model."),
  threat_model: z
    .union([Filepath, URI])
    .optional()
    .describe("Threat model doc path/URL."),
  secrets: z
    .object({
      manager: z
        .string()
        .optional()
        .describe("Secrets manager (e.g., env+keyring, vault)."),
      rotation_days: z
        .number()
        .int()
        .min(1)
        .optional()
        .describe("Rotation interval in days."),
    })
    .strict()
    .optional()
    .describe("Secret handling policy."),
  pii: z
    .array(z.string())
    .optional()
    .describe("PII fields/classes the system handles."),
})
  .strict()
  .describe(
    "Preventing harm: authn/z, secrets, data classes, abuse mitigations.",
  );

export const DeliveryEnvironments = FacetBase.extend({
  ci: z.array(z.string()).optional().describe("CI job names/stages."),
  packaging: z
    .array(z.enum(["docker", "tgz-cli", "zip", "container-image", "other"]))
    .optional()
    .describe("Packaging/distribution formats."),
  environments: z
    .array(z.enum(["local", "ci", "dev", "staging", "prod"]))
    .optional()
    .describe("Known deployment environments."),
  release_notes: z
    .array(Filepath)
    .optional()
    .describe("Paths to release notes/changelogs."),
})
  .strict()
  .describe("Build, test, package, and environment definitions.");

export const ObservabilityOps = FacetBase.extend({
  logs: z
    .object({
      format: z
        .enum(["json", "text", "other"])
        .optional()
        .describe("Log encoding format."),
      fields: z
        .array(z.string())
        .optional()
        .describe(
          "Canonical structured log fields (reqId, userId, latency...).",
        ),
    })
    .strict()
    .optional()
    .describe("Structured logging policy."),
  metrics: z.array(z.string()).optional().describe("Key metrics emitted."),
  traces: z
    .object({
      enabled: z.boolean().optional().describe("Tracing enabled?"),
      sampler: z.string().optional().describe("Sampler strategy name/config."),
    })
    .strict()
    .optional()
    .describe("Distributed tracing configuration."),
  dashboards: z
    .array(Filepath)
    .optional()
    .describe("Dashboard definition files."),
  alerts: z.array(AlertRule).optional().describe("Alerting rules."),
})
  .strict()
  .describe("How we see, debug, and operate the system in production.");

/* ========== Top-level catalog ========== */

export const GoldenPath = z
  .object({
    narrative: z
      .string()
      .min(1)
      .describe("Single end-to-end flow you optimize first (golden path)."),
    metric: Metric.optional().describe("Primary metric for the golden path."),
    notes: z.string().optional().describe("Additional context/assumptions."),
    extras: z
      .record(z.any())
      .optional()
      .describe("Extensibility for org-specific fields."),
  })
  .strict()
  .describe("Minimal, valuable workflow through the system.");

export const FacetsObject = z
  .object({
    domain_intent: DomainIntent,
    data_semantics: DataSemantics,
    types_contracts: TypesContracts,
    core_logic: CoreLogic(),
    interfaces_surfaces: InterfacesSurfaces,
    experience_ui: ExperienceUI,
    integration_orchestration: IntegrationOrchestration,
    quality_evidence: QualityEvidence,
    reliability_performance: ReliabilityPerformance,
    security_safety: SecuritySafety,
    delivery_environments: DeliveryEnvironments,
    observability_ops: ObservabilityOps,
  })
  .strict()
  .describe("All 12 facets required; each contains its own state.");

/** Small helper to keep Core Logic isolated and pure in code organization. */
function CoreLogic() {
  return FacetBase.extend({
    modules: z
      .array(z.string())
      .optional()
      .describe("Domain modules/services exposed."),
    invariants: z
      .array(z.string())
      .optional()
      .describe("Business invariants enforced."),
    ports: z
      .array(z.string())
      .optional()
      .describe("Named ports (interfaces) core logic depends on."),
  })
    .strict()
    .describe("Pure domain behavior and invariants.");
}

export const FacetsSchema = z
  .object({
    project: z.string().min(1).describe("Project slug or readable name."),
    description: z.string().optional().describe("One-paragraph overview."),
    owner: z.string().optional().describe("Primary owner/team."),
    status: z
      .enum(["skeleton", "mvp", "scale", "deprecated"])
      .optional()
      .describe("Lifecycle status of the project."),
    version: Semver.optional().describe(
      "Catalog schema/version for this file.",
    ),
    tags: z
      .array(z.string())
      .optional()
      .describe("Freeform labels for grouping/search."),
    created_at: z
      .string()
      .datetime()
      .optional()
      .describe("ISO timestamp when created."),
    updated_at: z
      .string()
      .datetime()
      .optional()
      .describe("ISO timestamp when last updated."),
    golden_path: GoldenPath.optional(),
    facets: FacetsObject,
    extensions: z
      .record(z.any())
      .optional()
      .describe("Arbitrary extension fields; ignored by core tooling."),
  })
  .strict()
  .describe("Top-level Facets catalog document.");

/* ========== Types & sample usage ========== */

export type FacetsCatalog = z.infer<typeof FacetsSchema>;

// Example: minimal valid document
export const minimalExample: FacetsCatalog = {
  project: "acme-task-manager",
  facets: {
    domain_intent: { state: "wip" },
    data_semantics: { state: "wip" },
    types_contracts: { state: "wip" },
    core_logic: { state: "wip" },
    interfaces_surfaces: { state: "wip" },
    experience_ui: { state: "wip" },
    integration_orchestration: { state: "planned" },
    quality_evidence: { state: "wip" },
    reliability_performance: { state: "planned" },
    security_safety: { state: "planned" },
    delivery_environments: { state: "wip" },
    observability_ops: { state: "planned" },
  },
};

// Example: validate
// const parsed = FacetsSchema.parse(minimalExample);
