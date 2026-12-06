import { useEffect, useState } from 'react'
import * as App from '../../api'
import { app } from '../../api'
import { PlanForm, PlanValue } from './PlanForm'
import './PlanForm.css'

const ONE_DAY_AIMS: Array<[string, string, string]> = [
  ['auto', 'Team decides', 'The team races as it sees fit.'],
  ['sprint', 'Sprint finish', 'The domestiques chase the break down for a sprint.'],
]

const STAGE_AIMS: Array<[string, string, string]> = [
  ['auto', 'Team decides', 'The team races as it sees fit.'],
  ['gc', 'GC', 'The team protects the leader: it waits for him and paces him back.'],
  ['stages', 'Stages', 'The team hunts stage wins.'],
  ['gc_sprints', 'GC and sprints', 'GC on the hard stages; the sprinter\'s day on the flat ones.'],
]

const STAGE_BREAK: Array<[string, string, string]> = [
  ['auto', 'Team decides', 'Riders the team can spare may go with moves.'],
  ['yes', 'Get a rider in', 'On hilly and mountain stages the team sends riders after the break.'],
  ['no', 'Stay out', 'The domestiques stay with the leader.'],
]

const wkg = (r: app.SquadRider) => (r.weight > 0 ? r.ftp / r.weight : 0)

function Seg({ label, options, value, onChange }: { label: string; options: Array<[string, string, string]>; value: string; onChange: (v: string) => void }) {
  return (
    <div className="plan-row">
      <span className="plan-label">{label}</span>
      <div className="plan-seg" role="radiogroup" aria-label={label}>
        {options.map(([v, text, help]) => (
          <button key={v} type="button" role="radio" aria-checked={value === v} className={value === v ? 'on' : ''} title={help} onClick={() => onChange(v)}>{text}</button>
        ))}
      </div>
    </div>
  )
}

/**
 * The player's plan for one of his races, used when it's simulated: what
 * the team rides for, the break, and (one-day races) where it makes the
 * race hard and where the leader attacks. "Leave it to the team" keeps the
 * AI's way of racing (and stops the reminder).
 */
export function SeasonPlan({ seasonId, eventId, onSaved }: { seasonId: number; eventId: number; onSaved: () => void }) {
  const [info, setInfo] = useState<app.RacePlanInfo | null>(null)
  const [value, setValue] = useState<PlanValue>({ leaderId: 0, break: 'auto', hardOn: [], attackOn: '' })
  const [aim, setAim] = useState('auto')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let live = true
    App.GetSeasonRacePlan(seasonId, eventId).then((p) => {
      if (!live) return
      setInfo(p)
      setAim(p.aim)
      setValue({ leaderId: p.leaderId, break: p.break, hardOn: p.hardOn ?? [], attackOn: p.attackOn })
    })
    return () => {
      live = false
    }
  }, [seasonId, eventId])

  if (!info) return <div className="empty-state">Loading the plan…</div>

  const save = async (v: PlanValue, a: string) => {
    setBusy(true)
    setError('')
    try {
      await App.SetSeasonRacePlan(seasonId, eventId, { leaderId: v.leaderId, aim: a, break: v.break, hardOn: v.hardOn, attackOn: v.attackOn })
      onSaved()
    } catch (e) {
      setError(String(e))
    } finally {
      setBusy(false)
    }
  }
  const leaveIt = () => save({ leaderId: value.leaderId, break: 'auto', hardOn: [], attackOn: '' }, 'auto')
  const oneDay = info.kind === 'oneday'
  const riders = [...info.riders].sort((a, b) => wkg(b) - wkg(a))

  return (
    <div className="season-plan">
      {riders.length === 0 ? (
        <p className="muted">None of your riders is planned for {info.name} yet: plan the squad in the riders' programmes first.</p>
      ) : oneDay ? (
        <>
          <PlanForm riders={riders as unknown as app.RiderInfo[]} points={info.points} value={value} onChange={setValue} />
          <div className="plan-form" style={{ marginTop: 18 }}>
            <Seg label="The finish" options={ONE_DAY_AIMS} value={aim} onChange={setAim} />
          </div>
          {value.attackOn && value.leaderId === 0 && <p className="plan-note warn">Pick who to ride for: the planned attack is his.</p>}
        </>
      ) : (
        <div className="plan-form">
          <div className="plan-row">
            <span className="plan-label">Ride for</span>
            <div className="plan-chips" role="radiogroup" aria-label="Ride for">
              <button type="button" role="radio" aria-checked={value.leaderId === 0} className={value.leaderId === 0 ? 'on' : ''} onClick={() => setValue({ ...value, leaderId: 0 })}>
                Team decides<small>its best climber</small>
              </button>
              {riders.map((r) => (
                <button key={r.id} type="button" role="radio" aria-checked={value.leaderId === r.id} className={value.leaderId === r.id ? 'on' : ''} onClick={() => setValue({ ...value, leaderId: r.id })}>
                  {r.name}<small>{wkg(r).toFixed(1)} W/kg · {r.specialty}</small>
                </button>
              ))}
            </div>
          </div>
          <Seg label="Aim" options={STAGE_AIMS} value={aim} onChange={setAim} />
          <Seg label="The break" options={STAGE_BREAK} value={value.break} onChange={(b) => setValue({ ...value, break: b })} />
          <p className="plan-note">For simulating it. Raced live, you plan each stage before its start.</p>
        </div>
      )}
      {error && <p className="error">{error}</p>}
      <div className="season-plan-actions">
        <button className="primary" onClick={() => save(value, aim)} disabled={busy || riders.length === 0}>Save the plan</button>
        <button className="secondary" onClick={leaveIt} disabled={busy}>Leave it to the team</button>
      </div>
    </div>
  )
}
