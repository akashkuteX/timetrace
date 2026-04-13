import { useState, useEffect } from 'react'
import axios from 'axios'

const API = 'http://localhost:3000'

export default function App() {
  const [spans, setSpans] = useState([])
  const [selectedTrace, setSelectedTrace] = useState(null)
  const [replaySteps, setReplaySteps] = useState([])
  const [currentStep, setCurrentStep] = useState(0)
  const [replaying, setReplaying] = useState(false)
  const [loading, setLoading] = useState(true)

  // Fetch all spans on load
  useEffect(() => {
    fetchTraces()
  }, [])

  const fetchTraces = async () => {
    try {
      const res = await axios.get(`${API}/traces`)
      setSpans(res.data.spans || [])
    } catch (err) {
      console.error('Failed to fetch traces:', err)
    } finally {
      setLoading(false)
    }
  }

  const selectTrace = async (traceId) => {
    try {
      const res = await axios.get(`${API}/traces/${traceId}/replay`)
      setSelectedTrace(traceId)
      setReplaySteps(res.data.steps || [])
      setCurrentStep(0)
      setReplaying(false)
    } catch (err) {
      console.error('Failed to fetch replay:', err)
    }
  }

  const startReplay = () => {
    setCurrentStep(0)
    setReplaying(true)
    let step = 0
    const interval = setInterval(() => {
      step++
      setCurrentStep(step)
      if (step >= replaySteps.length) {
        clearInterval(interval)
        setReplaying(false)
      }
    }, 800)
  }

  return (
    <div style={styles.container}>
      {/* Header */}
      <div style={styles.header}>
        <h1 style={styles.title}>TimeTrace</h1>
        <p style={styles.subtitle}>Distributed Systems Debugger</p>
      </div>

      <div style={styles.body}>
        {/* Left panel — spans table */}
        <div style={styles.panel}>
          <div style={styles.panelHeader}>
            <h2 style={styles.panelTitle}>Spans</h2>
            <button onClick={fetchTraces} style={styles.refreshBtn}>Refresh</button>
          </div>

          {loading ? (
            <p style={styles.muted}>Loading...</p>
          ) : spans && spans.length === 0 ? (
            <p style={styles.muted}>No spans yet. Send some events to Kafka.</p>
          ) : (
            <table style={styles.table}>
              <thead>
                <tr>
                  <th style={styles.th}>Service</th>
                  <th style={styles.th}>Operation</th>
                  <th style={styles.th}>Status</th>
                  <th style={styles.th}>Duration</th>
                  <th style={styles.th}>Action</th>
                </tr>
              </thead>
              <tbody>
                {spans && spans.map((span) => (
                  <tr key={span.span_id} style={styles.tr}>
                    <td style={styles.td}>{span.service_name}</td>
                    <td style={styles.td}>{span.operation}</td>
                    <td style={styles.td}>
                      <span style={span.status === 'ok' ? styles.badgeOk : styles.badgeError}>
                        {span.status}
                      </span>
                    </td>
                    <td style={styles.td}>{span.duration_ms}ms</td>
                    <td style={styles.td}>
                      <button
                        onClick={() => selectTrace(span.trace_id)}
                        style={styles.replayBtn}
                      >
                        Replay
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>

        {/* Right panel — replay */}
        {selectedTrace && (
          <div style={styles.panel}>
            <div style={styles.panelHeader}>
              <h2 style={styles.panelTitle}>Replay — {selectedTrace}</h2>
              <button
                onClick={startReplay}
                disabled={replaying}
                style={styles.startBtn}
              >
                {replaying ? 'Replaying...' : 'Start Replay'}
              </button>
            </div>

            <div style={styles.timeline}>
              {replaySteps.map((step, idx) => (
                <div
                  key={step.span_id}
                  style={{
                    ...styles.step,
                    opacity: idx < currentStep ? 1 : 0.2,
                    borderLeft: `3px solid ${step.status === 'ok' ? '#22c55e' : '#ef4444'}`,
                  }}
                >
                  <div style={styles.stepHeader}>
                    <span style={styles.stepNum}>Step {step.step}</span>
                    <span style={styles.stepService}>{step.service_name}</span>
                    <span style={styles.stepDuration}>{step.duration_ms}ms</span>
                  </div>
                  <div style={styles.stepOp}>{step.operation}</div>
                  <div style={styles.stepOffset}>+{step.offset_ms}ms offset</div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

const styles = {
  container: {
    fontFamily: 'monospace',
    background: '#0f172a',
    minHeight: '100vh',
    color: '#e2e8f0',
  },
  header: {
    padding: '24px 32px',
    borderBottom: '1px solid #1e293b',
    background: '#0f172a',
  },
  title: {
    margin: 0,
    fontSize: '24px',
    color: '#38bdf8',
    letterSpacing: '0.05em',
  },
  subtitle: {
    margin: '4px 0 0',
    fontSize: '13px',
    color: '#64748b',
  },
  body: {
    display: 'flex',
    gap: '24px',
    padding: '24px 32px',
  },
  panel: {
    flex: 1,
    background: '#1e293b',
    borderRadius: '8px',
    padding: '20px',
    border: '1px solid #334155',
  },
  panelHeader: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: '16px',
  },
  panelTitle: {
    margin: 0,
    fontSize: '16px',
    color: '#94a3b8',
    fontWeight: 500,
  },
  refreshBtn: {
    background: 'transparent',
    border: '1px solid #334155',
    color: '#94a3b8',
    padding: '6px 12px',
    borderRadius: '4px',
    cursor: 'pointer',
    fontSize: '12px',
  },
  startBtn: {
    background: '#0ea5e9',
    border: 'none',
    color: '#fff',
    padding: '6px 14px',
    borderRadius: '4px',
    cursor: 'pointer',
    fontSize: '12px',
  },
  muted: {
    color: '#475569',
    fontSize: '14px',
  },
  table: {
    width: '100%',
    borderCollapse: 'collapse',
    fontSize: '13px',
  },
  th: {
    textAlign: 'left',
    padding: '8px 12px',
    color: '#64748b',
    borderBottom: '1px solid #334155',
    fontWeight: 500,
  },
  tr: {
    borderBottom: '1px solid #1e293b',
  },
  td: {
    padding: '10px 12px',
    color: '#cbd5e1',
  },
  badgeOk: {
    background: '#166534',
    color: '#86efac',
    padding: '2px 8px',
    borderRadius: '4px',
    fontSize: '11px',
  },
  badgeError: {
    background: '#7f1d1d',
    color: '#fca5a5',
    padding: '2px 8px',
    borderRadius: '4px',
    fontSize: '11px',
  },
  replayBtn: {
    background: 'transparent',
    border: '1px solid #0ea5e9',
    color: '#0ea5e9',
    padding: '4px 10px',
    borderRadius: '4px',
    cursor: 'pointer',
    fontSize: '11px',
  },
  timeline: {
    display: 'flex',
    flexDirection: 'column',
    gap: '12px',
  },
  step: {
    background: '#0f172a',
    borderRadius: '4px',
    padding: '12px 16px',
    transition: 'opacity 0.3s ease',
  },
  stepHeader: {
    display: 'flex',
    gap: '12px',
    alignItems: 'center',
    marginBottom: '4px',
  },
  stepNum: {
    color: '#64748b',
    fontSize: '11px',
  },
  stepService: {
    color: '#38bdf8',
    fontSize: '13px',
    fontWeight: 500,
  },
  stepDuration: {
    color: '#94a3b8',
    fontSize: '11px',
    marginLeft: 'auto',
  },
  stepOp: {
    color: '#e2e8f0',
    fontSize: '13px',
  },
  stepOffset: {
    color: '#475569',
    fontSize: '11px',
    marginTop: '2px',
  },
}