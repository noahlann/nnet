package nnet

import (
	metricspkg "github.com/noahlann/nnet/pkg/metrics"
)

// Metrics 指标类型别名
type Metrics = metricspkg.Metrics

// NewMetrics 创建指标实例
func NewMetrics() Metrics {
	return metricspkg.NewMetrics()
}

// PrometheusExporter 导出器类型别名
type PrometheusExporter = metricspkg.PrometheusExporter

// NewPrometheusExporter 创建 Prometheus 导出器
func NewPrometheusExporter(m Metrics) *PrometheusExporter {
	return metricspkg.NewPrometheusExporter(m)
}
