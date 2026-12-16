// Package licensing 实现 LingGenAI-enterprise-kb 授权子系统（REQ-13/21/22）。
// Ed25519 License 验签、状态机（trial/active/expired/invalid）、
// 版本与功能门控（LITE/ENT FeatureGate）。与上游核心隔离，经中间件接入。
package licensing
