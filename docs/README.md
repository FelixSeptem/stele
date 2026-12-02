# Stele 文档

这是供评估、运行、集成或扩展 Stele 的开发者使用的文档入口。[仓库 README](../README.md)
是简短的项目概览；本页把下一步工作映射到相应层级的细节。

## 从这里开始

1. 阅读[入门指南](getting-started.md)，运行本地开发栈。
2. 阅读[架构](architecture.md)，理解运行时与记忆流程。
3. 在[集成 Stele](#集成-stele) 中选择集成边界。
4. 需要判断记忆质量或发布证据时，进入[评估与维护 Stele](#评估与维护-stele)。

## 理解 Stele

- [架构](architecture.md) 说明核心流程与边界。
- [关键组件](components.md) 将 Go 包映射到各自的职责。
- [最佳实践](best-practices.md) 覆盖安全的应用程序集成方式。
- [披露与来源信任](context-disclosure-and-source-trust.md) 说明来源标签与披露策略
  如何约束返回的上下文。
- [双时态事实有效性](bi-temporal-fact-validity.md) 解释记录时间与有效时间的区别，
  以及 `as_of`、`valid_from`、`valid_to` 的历史读取语义。
- [层级记忆分块](chunking.md) 说明父级/子级分块与检索投影。
- [上下文投影](context-projections.md) 说明版本化上下文投影与常驻上下文评估。
- [查询分析依赖说明](query-analysis-dependency-notes.md) 记录查询理解与检索规划的依赖边界。

### 受治理洞察

以下能力只在显式策略下进入上下文，默认不暴露给普通检索：

- [矛盾洞察](governed-contradiction-insights.md)
- [目标洞察一致性](governed-goal-insights-conformance.md)
- [目标可见性一致性](governed-goal-visibility-conformance.md)
- [自主推理洞察](governed-autonomous-reasoning-insights.md)
- [记忆意图与反思](governed-memory-intents-reflection.md)
- [运维策略优先级](governed-operation-policy-precedence.md)

## 运行 Stele

- [入门指南](getting-started.md) 是简短的本地首次运行教程。
- [自托管](self-hosting.md) 是配置、迁移、备份、恢复与故障恢复的运维参考。
- [调度运行历史](scheduler-run-history.md) 说明周期性派发与持久化运行记录。
- [迁移实现说明](migration-implementation-notes.md) 记录 schema 迁移的执行与回滚细节。
- [双时态迁移与回滚](bi-temporal-migration-and-rollback.md) 覆盖有效时间列的上线与回滚。

## 集成 Stele

- 需要受治理上下文或记忆写入的公共 agent 运行时，使用
  [Provider 参考](agent-runtime-memory-provider.md)。
- 需要按步骤持久化的 task/run/handoff/compilation 引用时，使用
  [持久引用](provider-durable-references.md)。
- 需要理解运行时上报证据如何进入有用性反馈时，使用
  [证据投影维护](provider-evidence-projections.md)。
- 希望 Agent 宿主直接以 MCP 只读接入，或管理员执行检查、写入与审阅工作流，使用
  [MCP 集成指南](integrations/mcp-agent-skill.md)。
- 导入既有记忆仓库时，使用[记忆仓库导入](integrations/memory-repository-import.md)；
  解析细节见[Markdown 解析器说明](memory-repository-markdown-parser.md)。
- 构建针对具体端点的服务客户端时，使用 [OpenAPI 源](../openapi/spec.go)。
  必须保留认证与精确作用域规则。

## 评估与维护 Stele

- [本地 agent 记忆基准](local-agent-memory-benchmark.md) 覆盖 v1/v2/v3 bundle、离线执行与
  令牌成本报告。
- [基准就绪评审](benchmark-readiness-review.md) 说明数据集许可证、就绪门禁与运行前提。
- [检索质量基线](retrieval-quality-baseline.md) 记录检索指标与回归判据。
- [检索发布门禁](retrieval-release-gate.md) 与[发布检查清单](retrieval-release-checklist.md)
  定义可观测的发布前提。
- [检索表示实验](retrieval-progressive-context-experiments.md) 比较精确摘录、主题投影与
  层级证据表示，且不改变普通检索。
- [上下文投影评估](context-projections.md#证据门控的常驻上下文评估)
  比较常驻上下文放置策略，只提出建议、不激活策略。

## 扩展与维护 Stele

- 查阅 [Stele v1 路线图](roadmaps/2026-05-28-stele-v1-roadmap.md) 了解基线状态与
  后续优先级，以及[证据验证的记忆维护路线图](roadmaps/2026-11-08-evidence-verified-memory-maintenance-roadmap.md)
  了解受 Anthropic 启发的验证、更正与评估待办。
- 变更 Go 包的职责归属之前，先阅读[关键组件](components.md)。
- 部署与恢复操作使用[自托管](self-hosting.md)。
- 提出变更时，遵循仓库的[文档检查](documentation_test.go)与
  [OpenSpec 变更](../openspec/changes)。
- 精确行为以 [OpenAPI 契约](../openapi/spec.go)、版本化 Provider 契约和 OpenSpec
  要求为权威；概览性文字只解释意图，不覆盖这些契约。
- 阅读 [OpenSpec 配置](../openspec/config.yaml) 了解仓库变更流程，阅读
  [已归档变更](../openspec/changes/archive) 了解既往设计与实现记录。

## 权威参考

| 关注点 | 权威来源 |
| --- | --- |
| HTTP 请求/响应结构 | [OpenAPI 源](../openapi/spec.go) |
| 公共运行时集成 | [Provider 参考](agent-runtime-memory-provider.md) 及其版本化能力 |
| 管理员工具 | [MCP 集成指南](integrations/mcp-agent-skill.md) |
| Agent 直接只读接入 | [MCP 集成指南](integrations/mcp-agent-skill.md) |
| 部署与运维 | [自托管参考](self-hosting.md) |
| 检索质量与发布门禁 | [检索质量基线](retrieval-quality-baseline.md) 与[发布门禁](retrieval-release-gate.md) |
| 变更要求与设计理由 | [OpenSpec 配置](../openspec/config.yaml) 与[活跃变更](../openspec/changes) |
