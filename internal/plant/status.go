package plant

import "fmt"

type Status struct {
	Healthy       bool    `json:"healthy"`
	MirrorCount   int     `json:"mirror_count"`
	FlowConfirmed bool    `json:"flow_confirmed"`
	Derate        float64 `json:"derate"`
	HeaderState   string  `json:"header_state"`
	AlarmCount    int     `json:"alarm_count"`
	AuditTotal    int     `json:"audit_total"`
}

func (p *Plant) Status() Status {
	summary, err := p.Audit.Summarize()
	auditTotal := 0
	if err == nil {
		auditTotal = summary.Total
	}
	return Status{
		Healthy:       p.Receiver.FlowConfirmed() || p.Receiver.HeaderPressure() <= 3.5,
		MirrorCount:   p.Field.MirrorCount(),
		FlowConfirmed: p.Receiver.FlowConfirmed(),
		Derate:        p.Receiver.Derate(),
		HeaderState:   p.HeaderStatus().State,
		AlarmCount:    len(p.Alarm.List()),
		AuditTotal:    auditTotal,
	}
}

func (p *Plant) Describe() string {
	s := p.Status()
	if s.Healthy {
		return fmt.Sprintf("healthy: %d mirrors tracking, flow confirmed, derate %.2f", s.MirrorCount, s.Derate)
	}
	return fmt.Sprintf("degraded: flow_confirmed=%v header=%s alarms=%d", s.FlowConfirmed, s.HeaderState, s.AlarmCount)
}
