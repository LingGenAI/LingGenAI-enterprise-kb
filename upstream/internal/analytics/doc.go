// Package analytics 提供 ChatBI 经营分析能力（REQ-18）。
// 子模块规划：dataset（分析数据集物化）、semantic（语义层/指标口径）、
// text2sql（只读 SQL 生成与校验）、report（图表报表）、opportunity（商机挖掘）。
// 约束：对业务库只读；SQL 统一经执行器静态校验（P-15/P-16）。
package analytics
