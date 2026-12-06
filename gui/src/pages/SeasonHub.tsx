import { Fragment, useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'
import * as App from '../api'
import { director, app } from '../api'
import { Jersey } from '../components/race/Jersey'
import { RiderLink } from '../components/RiderProfile'
import { PlanForm, PlanValue } from '../components/race/PlanForm'
import { SeasonPlan } from '../components/race/SeasonPlan'
import { formatGap } from '../sim/shared'
import './Season.css'
import { teamColor } from '../sim/teamColors'

type Tab = 'overview' | 'calendar' | 'team' | 'standings' | 'contracts' | 'finances' | 'history'

/** The season of the page (rider panels compare within its field). */
function useSeasonId(): number {
  return Number(useParams().seasonId)
}

/** Thousand euro → "€1.2M" / "€450k". */
function money(k: number): string {
  return k >= 1000 ? `€${(k / 1000).toFixed(1)}M` : `€${k}k`
}

const CATEGORY: Record<string, { label: string; badge: string }> = {
  monument: { label: 'monument', badge: 'climb' },
  classic: { label: 'classic', badge: 'hilly' },
  grandtour: { label: 'grand tour', badge: 'stage tdf' },
  weeklong: { label: 'week-long', badge: 'stage other' },
  worlds: { label: 'world championships', badge: 'worlds' },
  nationals: { label: 'national championships', badge: 'nationals' },
}

/** The jersey a rider wears (world or national champion). */
function ChampionJersey({ title }: { title: string }) {
  if (!title) return null
  return <span className={`jersey${title === 'World champion' ? ' world' : ''}`}>{title}</span>
}

function CategoryBadge({ category }: { category: string }) {
  const c = CATEGORY[category] ?? { label: category, badge: '' }
  return <span className={`badge ${c.badge}`}>{c.label}</span>
}

/** The 1-100 ratings that shape a rider's racing, for a tooltip. */
function ratingsTitle(r: app.RiderInfo): string {
  return `Climbing ${r.climbing} · Punch ${r.punch} · Repeated efforts ${r.repeatability} · Cobbles ${r.handling} · Endurance ${r.endurance} · Sprint ${r.sprint} · TT ${r.tt}`
}

function eventDates(e: app.SeasonEventInfo): string {
  return e.days > 1 ? `${e.start} – ${e.end}` : e.start
}

/** The season's main screen. */
function SeasonHub() {
  const { seasonId } = useParams()
  const id = Number(seasonId)
  const location = useLocation()
  // The race just raced (back from the race screen, or just simulated): its
  // result opens the overview.
  const [justRaced, setJustRaced] = useState<number>((location.state as { justRaced?: number } | null)?.justRaced ?? 0)
  const [hub, setHub] = useState<app.SeasonHub | null>(null)
  const [tab, setTab] = useState<Tab>('overview')
  const [error, setError] = useState('')

  // Another season: start from its overview.
  useEffect(() => {
    setTab('overview')
    setHub(null)
  }, [id])

  const reload = useCallback(async () => {
    try {
      setHub(await App.GetSeasonHub(id))
    } catch (e) {
      setError(String(e))
    }
  }, [id])
  useEffect(() => {
    reload()
  }, [reload])

  if (error) {
    return (
      <div className="error-message">
        <h2>Season not found</h2>
        <p>{error}</p>
        <Link to="/season"><button className="primary">← Seasons</button></Link>
      </div>
    )
  }
  if (!hub) return <div className="empty-state">Loading the season…</div>
  const s = hub.season
  const offseason = s.phase === 'offseason'

  return (
    <div className="season page-enter" key={id}>
      <header className="season-head">
        <div className="season-title">
          <span className="muted">{s.name} · {offseason ? `transfer window before ${s.year}` : `${s.year} · ${s.date}`} · {hub.roster} riders</span>
          <h1><i className="team-bar" style={{ background: teamColor(s.team) }} />{s.team}</h1>
        </div>
        <div className="season-money" role="button" tabIndex={0} title="Open the finances" onClick={() => setTab('finances')} onKeyDown={(e) => e.key === 'Enter' && setTab('finances')}>
          <div title="Your wage budget for the year"><span>Budget</span><b>{money(s.budget)}</b></div>
          <div title="Salaries of the riders under contract now"><span>Wages</span><b className={hub.wages > s.budget ? 'warn' : ''}>{money(hub.wages)}</b></div>
          {!offseason && (
            <div title="Committed for next year: riders under contract beyond this year and riders signed for next year">
              <span>Next year · {hub.nextRiders} riders</span><b>{money(hub.nextCommitted)}</b>
            </div>
          )}
          {!offseason && (
            <div title="The board's confidence in you: objectives met add to it, objectives missed take away">
              <span>Board</span><b className={hub.confidence < 35 ? 'warn' : 'accent'}>{Math.round(hub.confidence)}%</b>
            </div>
          )}
          {!offseason && (
            <div title="The sponsor's satisfaction: its goals met add to it, goals missed take away">
              <span>Sponsor</span><b className={hub.satisfaction < 35 ? 'warn' : 'accent'}>{Math.round(hub.satisfaction)}%</b>
            </div>
          )}
        </div>
      </header>

      <nav className="season-tabs" role="tablist">
        {(['overview', 'calendar', 'team', 'finances', 'standings', 'contracts', 'history'] as Tab[]).map((t) => (
          <button key={t} role="tab" aria-selected={tab === t} className={tab === t ? 'on' : ''} onClick={() => setTab(t)}>
            {t === 'contracts' ? (offseason ? 'Transfer window' : 'Contracts') : t[0].toUpperCase() + t.slice(1)}
          </button>
        ))}
      </nav>

      {tab === 'overview' && <Overview hub={hub} reload={reload} openTab={setTab} justRaced={justRaced} onRaced={setJustRaced} />}
      {tab === 'calendar' && <Calendar hub={hub} reload={reload} />}
      {tab === 'team' && <Team hub={hub} reload={reload} />}
      {tab === 'standings' && <Standings hub={hub} />}
      {tab === 'contracts' && <Contracts hub={hub} reload={reload} />}
      {tab === 'finances' && <Finances hub={hub} openTab={setTab} reload={reload} />}
      {tab === 'history' && <History hub={hub} />}
    </div>
  )
}

function Overview({ hub, reload, openTab, justRaced, onRaced }: {
  hub: app.SeasonHub
  reload: () => Promise<void>
  openTab: (t: Tab) => void
  justRaced: number
  onRaced: (eventId: number) => void
}) {
  const s = hub.season
  const offseason = s.phase === 'offseason'
  const [busy, setBusy] = useState(false)
  const [yearNews, setYearNews] = useState<app.NewsInfo[] | null>(null)

  const endYear = async () => {
    setBusy(true)
    try {
      setYearNews(await App.EndSeasonYear(s.id))
      await reload()
    } finally {
      setBusy(false)
    }
  }
  const startYear = async () => {
    setBusy(true)
    try {
      await App.StartSeasonYear(s.id)
      setYearNews(null)
      await reload()
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
    {!offseason && <SeasonStrip hub={hub} />}
    <div className="season-grid">
      <div className="season-main">
        {/* The next race first: its Simulate button stays where it was when
            the last race's result arrives (below it), so races can be
            simulated one after another without scrolling. */}
        {hub.next && !offseason && <NextRace hub={hub} reload={reload} onRaced={onRaced} />}
        {justRaced > 0 && <RaceSummary hub={hub} eventId={justRaced} onClose={() => onRaced(0)} />}
        {hub.yearOver && (
          <section className="card next-race">
            <h2>The {s.year} season is over</h2>
            <p className="muted">Close the year: the board gives its verdict and sets next year's budget, contracts run out, riders age, some retire and young riders turn pro. Then the transfer window opens.</p>
            <p className="muted">Riders whose contracts end now leave unless you've renewed them (Contracts).</p>
            <div className="actions">
              <button className="secondary" onClick={() => openTab('contracts')}>Contracts first</button>
              <button className="primary" onClick={endYear} disabled={busy}>{busy ? 'Closing the year…' : `Close ${s.year}`}</button>
            </div>
          </section>
        )}
        {offseason && (hub.sacked || hub.jobs.length > 0) && <JobOffers hub={hub} reload={reload} />}
        {offseason && (
          <section className="card next-race">
            <h2>Transfer window</h2>
            <p className="muted">
              Sign free agents before the {s.year} season. When you start the season the other teams sign the rest, and the calendar, programmes and the board's objectives are drawn up.
            </p>
            {yearNews && (
              <ul className="news compact">
                {yearNews.filter((n) => n.mine).map((n, i) => <li key={i} className="mine">{n.text}</li>)}
              </ul>
            )}
            <div className="actions">
              <button className="secondary" onClick={() => openTab('contracts')}>Free agents</button>
              <button className="primary" onClick={startYear} disabled={busy || hub.sacked} title={hub.sacked ? 'Take one of the jobs offered first' : undefined}>{busy ? 'Starting…' : `Start ${s.year}`}</button>
            </div>
          </section>
        )}
        {!offseason && hub.wishes.length > 0 && <Wishes hub={hub} reload={reload} />}
        {!offseason && <Objectives hub={hub} />}
        {!offseason && <Objectives hub={hub} sponsor />}
        <section className="card">
          <h2>News</h2>
          <ul className="news">
            {hub.news.map((n, i) => (
              <li key={i} className={n.mine ? 'mine' : ''}><span className="muted">{n.date}</span> {n.text}</li>
            ))}
          </ul>
        </section>
      </div>
      <aside className="season-side">
        <section className="card">
          <h2>Recent races</h2>
          <ul className="recent">
            {hub.events.filter((e) => e.done).slice(-6).reverse().map((e) => (
              <li key={e.id}>
                <span className="race-name">{e.name}</span>
                <span className="muted">{e.podium[0] ?? ''}</span>
                {e.mine && <span className="mine-result">{e.mine}</span>}
              </li>
            ))}
            {hub.events.every((e) => !e.done) && <li className="muted">No races yet.</li>}
          </ul>
        </section>
        <section className="card">
          <h2>Team ranking{offseason ? ` ${s.year - 1}` : ''}</h2>
          <TeamTable rows={hub.teams.slice(0, 12)} mineRow={hub.teams.find((t) => t.mine)} />
        </section>
      </aside>
    </div>
    </>
  )
}

const WISH_STATUS: Record<string, string> = {
  promised: 'Promised',
  refused: 'Refused',
  kept: 'Kept',
  broken: 'Broken',
  excused: 'Excused',
  ignored: 'Unanswered',
  granted: 'Granted',
}

/** Riders' wishes: open ones to answer, promises to keep, and how the
 * year's went. */
function Wishes({ hub, reload }: { hub: app.SeasonHub; reload: () => Promise<void> }) {
  const sid = hub.season.id
  const [msg, setMsg] = useState('')
  const [showAll, setShowAll] = useState(false)
  const answer = async (w: app.WishInfo, choice: string) => {
    setMsg(await App.RespondWish(sid, w.id, choice))
    await reload()
  }
  const open = hub.wishes.filter((w) => w.status === 'open')
  const promised = hub.wishes.filter((w) => w.status === 'promised')
  const settled = hub.wishes.filter((w) => w.status !== 'open' && w.status !== 'promised')
  const when = (w: app.WishInfo) => (w.eventDate ? <span className="muted"> · {w.eventDate}</span> : null)
  return (
    <section className="card wishes">
      <h2>Your riders' wishes</h2>
      <p className="muted small">A promise lifts a rider now and a lot more when you keep it; a broken promise hurts more than saying no. A lead is kept when he finishes as the team's best placed (on GC in a stage race). Unhappy riders race worse and look elsewhere.</p>
      {msg && <div className="reply ok">{msg}</div>}
      {open.length > 0 && (
        <ul className="wish-list">
          {open.map((w) => (
            <li key={w.id} className="wish open">
              <span>{w.text}{when(w)}</span>
              <span className="wish-actions">
                {w.kind === 'rivalry' ? (
                  <>
                    <button className="secondary" onClick={() => answer(w, 'promise')}>{w.riderName} leads</button>
                    <button className="secondary" onClick={() => answer(w, 'promise_other')}>{w.otherName} leads</button>
                    <button className="link" onClick={() => answer(w, 'refuse')}>Neither</button>
                  </>
                ) : (
                  <>
                    <button className="secondary" onClick={() => answer(w, 'promise')}>{w.kind === 'raise' ? 'Grant' : 'Promise'}</button>
                    <button className="link" onClick={() => answer(w, 'refuse')}>Refuse</button>
                  </>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
      {promised.length > 0 && (
        <ul className="wish-list">
          {promised.map((w) => (
            <li key={w.id} className="wish promised"><span className="wish-tag">Promised</span><span>{w.text}{when(w)}</span></li>
          ))}
        </ul>
      )}
      {settled.length > 0 && (
        <>
          <button className="link" onClick={() => setShowAll(!showAll)}>{showAll ? 'Hide' : 'Show'} the year's other wishes ({settled.length})</button>
          {showAll && (
            <ul className="wish-list">
              {settled.map((w) => (
                <li key={w.id} className={`wish ${w.status}`}><span className="wish-tag">{WISH_STATUS[w.status] ?? w.status}</span><span>{w.text}</span></li>
              ))}
            </ul>
          )}
        </>
      )}
    </section>
  )
}

/** The promises and open wishes riding on an event, by the squad picker:
 * whether the squad as picked keeps them. */
function PromisesFor({ hub, eventId, picked, riders }: { hub: app.SeasonHub; eventId: number; picked: number[]; riders: app.SquadRider[] }) {
  const ws = hub.wishes.filter((w) => w.eventId === eventId && (w.status === 'promised' || w.status === 'open'))
  if (ws.length === 0) return null
  const fit = new Map(riders.map((r) => [r.id, r.fit]))
  const lines = ws.map((w) => {
    const lead = w.kind === 'lead' || w.kind === 'rivalry'
    const inSquad = picked.includes(w.riderId)
    const stronger = lead ? riders.filter((r) => picked.includes(r.id) && r.id !== w.riderId && r.fit > (fit.get(w.riderId) ?? 0)).map((r) => r.name) : []
    let state = inSquad ? 'in the squad' : 'not picked'
    if (lead && inSquad && stronger.length) state = `picked, but ${stronger.join(', ')} suit${stronger.length === 1 ? 's' : ''} the race better`
    const head = w.status === 'promised' ? 'Promised' : 'Wants'
    const what = w.kind === 'ride' ? `${w.riderName} rides` : `${w.riderName} leads`
    return { key: w.id, text: `${head}: ${what} (${state}).`, warn: !inSquad || stronger.length > 0 }
  })
  return (
    <ul className="promises">
      {lines.map((l) => <li key={l.key} className={l.warn ? 'warn' : ''}>{l.text}</li>)}
    </ul>
  )
}

/** The year at a glance: every event on a January–October line, Grand Tours
 * as bars, our wins in yellow, today marked. */
function SeasonStrip({ hub }: { hub: app.SeasonHub }) {
  const year = hub.season.year
  const t0 = Date.UTC(year, 0, 1)
  const t1 = Date.UTC(year, 9, 31)
  const W = 1000
  // Event dates come as "8 Mar" (the season's year), today as "6 Apr 2026".
  const x = (d: string) => {
    const t = Date.parse(/\d{4}/.test(d) ? `${d} UTC` : `${d} ${year} UTC`)
    return isNaN(t) ? -1 : Math.max(0, Math.min(W, ((t - t0) / (t1 - t0)) * W))
  }
  const today = x(hub.season.date)
  const won = (e: app.SeasonEventInfo) => e.mine.startsWith('1st')
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct']
  const big = hub.events.filter((e) => e.days >= 21)
  return (
    <section className="season-strip" aria-label="The season">
      <svg viewBox={`0 -26 ${W} 80`} width="100%" role="img" aria-label={`${hub.events.filter((e) => e.done).length} of ${hub.events.length} races done, ${hub.events.filter(won).length} won`}>
        <line x1={0} x2={W} y1={10} y2={10} className="ss-line" />
        {today >= 0 && <line x1={0} x2={today} y1={10} y2={10} className="ss-done" />}
        {big.map((e) => (
          <g key={e.id}>
            <rect x={x(e.start)} y={3} width={Math.max(8, x(e.end) - x(e.start))} height={14} rx={7} className={`ss-gt${won(e) ? ' won' : ''}`} />
            <text x={(x(e.start) + x(e.end)) / 2} y={-6} textAnchor="middle" className="ss-label">{e.name}</text>
          </g>
        ))}
        {hub.events.filter((e) => e.days < 21).map((e) => (
          <circle key={e.id} cx={x(e.start)} cy={10} r={won(e) ? 5 : 3} className={`ss-ev${e.done ? ' done' : ''}${won(e) ? ' won' : ''}${hub.next?.id === e.id ? ' next' : ''}`}>
            <title>{`${e.name}${e.mine ? `: ${e.mine}` : ''}`}</title>
          </circle>
        ))}
        {today >= 0 && (
          <g>
            <line x1={today} x2={today} y1={-4} y2={24} className="ss-today" />
            <text x={today} y={36} textAnchor="middle" className="ss-today-label">today</text>
          </g>
        )}
        {months.map((m) => (
          <text key={m} x={x(`1 ${m}`)} y={50} className="ss-month">{m}</text>
        ))}
      </svg>
    </section>
  )
}

function Objectives({ hub, sponsor }: { hub: app.SeasonHub; sponsor?: boolean }) {
  const objs = hub.objectives.filter((o) => !!o.sponsor === !!sponsor)
  if (objs.length === 0) return null
  const level = sponsor ? hub.satisfaction : hub.confidence
  const s = hub.season
  return (
    <section className="card">
      <h2>{sponsor ? "The sponsor's goals" : "The board's objectives"}</h2>
      {sponsor && (
        <p className="muted small">
          The sponsor pays {money(s.sponsor)} of your budget, under contract to {s.sponsorUntil}.
          {hub.sponsorLeaves ? ' Its contract ends this year: as things stand it would not renew.' : ''}
        </p>
      )}
      <ul className="objectives">
        {objs.map((o, i) => {
          const state = o.met ? 'met' : o.excused ? 'excused' : o.decided ? 'missed' : 'open'
          let now = ''
          if (o.kind === 'team_rank' && o.current) now = `${ordinal(o.current)} now`
          if (o.kind === 'wins' || o.kind === 'podiums' || o.kind === 'top_tens') now = `${o.current} of ${o.target}`
          if ((o.kind === 'place' || o.kind === 'stage_pod') && o.current) now = `best ${ordinal(o.current)}`
          if (o.kind === 'stage_win' && o.decided) now = o.met ? 'won' : 'no stage'
          if (o.kind === 'ride' && o.decided) now = o.met ? 'rode' : o.excused ? 'injured, excused' : 'did not ride'
          if (o.kind === 'ride' && !o.decided && o.excused) now = 'injured'
          return (
            <li key={i} className={state}>
              <span className="obj-mark" aria-label={state}>{o.met ? <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round"><path d="m5 12 5 5 9-10" /></svg> : o.decided && !o.excused ? <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg> : <i className="obj-open" />}</span>
              <span>{o.text}</span>
              <span className="muted">{now}</span>
            </li>
          )
        })}
      </ul>
      <div className="confidence" title={sponsor ? 'Sponsor satisfaction' : 'Board confidence'}>
        <i style={{ width: `${level}%` }} className={level < 35 ? 'low' : ''} />
      </div>
      {!sponsor && (
        <p className={`small job ${hub.jobSecurity === 'safe' ? 'muted' : 'warn'}`}>
          Your job: {hub.jobSecurity === 'at risk' ? 'at risk. As things stand the board would sack you at the year\'s end' : hub.jobSecurity === 'under pressure' ? 'under pressure after a poor year. Another one (below 35%) and the board sacks you' : 'safe'}.
          {' '}Reputation {Math.round(hub.reputation)}.
        </p>
      )}
    </section>
  )
}

/** Teams offering the player their job (in the off-season); after a
 *  sacking he must take one before the year starts. */
function JobOffers({ hub, reload }: { hub: app.SeasonHub; reload: () => Promise<void> }) {
  const [busy, setBusy] = useState('')
  const [err, setErr] = useState('')
  const accept = async (team: string) => {
    setBusy(team)
    setErr('')
    try {
      await App.AcceptSeasonJob(hub.season.id, team)
      await reload()
    } catch (e) {
      setErr(String(e))
    } finally {
      setBusy('')
    }
  }
  return (
    <section className="card next-race">
      <h2>{hub.sacked ? 'You have been sacked' : 'Other teams want you'}</h2>
      <p className="muted">
        {hub.sacked
          ? `The board of ${hub.season.team} has let you go. Take one of these jobs before the ${hub.season.year} season starts.`
          : `Take one of these jobs for ${hub.season.year}, or stay with ${hub.season.team}: offers you don't take lapse when the season starts.`}
        {' '}Your reputation: {Math.round(hub.reputation)}. Moving, you take over the team's riders, budget, sponsor and staff.
      </p>
      {err && <p className="warn small">{err}</p>}
      <table className="roster">
        <thead>
          <tr><th>Team</th><th className="num">Strength</th><th className="num">Riders</th><th className="num">Budget</th><th>The board would want</th><th /></tr>
        </thead>
        <tbody>
          {hub.jobs.map((j) => (
            <tr key={j.team}>
              <td><i className="team-bar" style={{ background: teamColor(j.team) }} />{j.team}</td>
              <td className="num">{ordinal(j.rank)}</td>
              <td className="num">{j.riders}</td>
              <td className="num">{money(j.budget)}</td>
              <td className="muted">top {j.expected} in the team ranking</td>
              <td className="num"><button className="primary" disabled={!!busy} onClick={() => accept(j.team)}>{busy === j.team ? 'Moving…' : 'Take the job'}</button></td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  )
}

function ordinal(n: number): string {
  const s = n % 100 >= 11 && n % 100 <= 13 ? 'th' : ({ 1: 'st', 2: 'nd', 3: 'rd' } as Record<number, string>)[n % 10] ?? 'th'
  return `${n}${s}`
}

/** The next race: pick the squad, then race it live or simulate it. */
function NextRace({ hub, reload, onRaced }: { hub: app.SeasonHub; reload: () => Promise<void>; onRaced: (eventId: number) => void }) {
  const sid = useSeasonId()
  const navigate = useNavigate()
  const s = hub.season
  const next = hub.next!
  const [squad, setSquad] = useState<app.SquadInfo | null>(null)
  const [picked, setPicked] = useState<number[]>([])
  const [busy, setBusy] = useState(false)
  const [planning, setPlanning] = useState(false)
  const [plan, setPlan] = useState<PlanValue>({ leaderId: 0, break: 'auto', hardOn: [], attackOn: '' })
  const [saved, setSaved] = useState<app.RacePlanInfo | null>(null)
  const [planOpen, setPlanOpen] = useState(false)

  const loadPlan = useCallback(async () => {
    if (next.category === 'worlds' || next.category === 'nationals') return
    const p = await App.GetSeasonRacePlan(s.id, next.id)
    setSaved(p)
    // Raced live, the plan starts from the one made for simulating it.
    setPlan({ leaderId: p.leaderId, break: p.break, hardOn: p.hardOn ?? [], attackOn: p.attackOn })
  }, [s.id, next.id, next.category])

  useEffect(() => {
    let live = true
    App.GetSeasonSquad(s.id, next.id).then((sq) => {
      if (!live) return
      setSquad(sq)
      setPicked(sq.riders.filter((r) => r.planned && r.available).map((r) => r.id))
      setPlanning(false)
      setPlanOpen(false)
    })
    loadPlan()
    return () => {
      live = false
    }
  }, [s.id, next.id, loadPlan])

  const planSaved = async () => {
    setPlanOpen(false)
    await loadPlan()
    await reload()
  }
  const leaveToTeam = async () => {
    await App.SetSeasonRacePlan(s.id, next.id, { leaderId: saved?.leaderId ?? 0, aim: 'auto', break: 'auto', hardOn: [], attackOn: '' })
    await planSaved()
  }

  const toggle = async (rid: number) => {
    if (!squad) return
    const on = picked.includes(rid)
    if (!on && picked.length >= squad.size) return
    const nextPicks = on ? picked.filter((x) => x !== rid) : [...picked, rid]
    setPicked(nextPicks)
    await App.SetSeasonSquad(s.id, next.id, nextPicks)
  }

  const simulate = async () => {
    setBusy(true)
    try {
      await App.SimulateSeasonEvent(s.id, next.id)
      onRaced(next.id)
      await reload()
    } finally {
      setBusy(false)
    }
  }

  const raceLive = () => {
    const season = { seasonId: s.id, eventId: next.id }
    if (next.kind === 'stagerace') {
      navigate(`/stage-race-sim/${next.refId}`, { state: { interactiveMode: true, controlledTeam: s.team, season, eventName: next.name } })
      return
    }
    if (!planning) {
      setPlanning(true)
      return
    }
    navigate(`/simulation/${next.refId}`, {
      state: { race: squad?.race, interactiveMode: true, controlledTeam: s.team, plan, season },
    })
  }

  const pickedRiders = useMemo(() => (squad?.riders ?? []).filter((r) => picked.includes(r.id)), [squad, picked])
  const champ = next.category === 'worlds' || next.category === 'nationals'

  return (
    <section className="card next-race">
      <div className="next-head">
        <div>
          <span className="next-kicker">Next · {eventDates(next)} · {next.days} {next.days > 1 ? 'days' : 'day'}</span>
          <h2>{next.name}</h2>
          <p className="muted"><CategoryBadge category={next.category} /></p>
        </div>
        <div className="actions">
          {champ ? (
            <button className="primary" onClick={simulate} disabled={busy}>{busy ? 'Racing…' : 'Simulate'}</button>
          ) : (
            <>
              <button className="secondary" onClick={simulate} disabled={busy || picked.length === 0}>{busy ? 'Racing…' : 'Simulate'}</button>
              <button className="primary" onClick={raceLive} disabled={busy || picked.length === 0}>
                {next.kind === 'oneday' && planning ? 'Start the race' : 'Race it live'}
              </button>
            </>
          )}
        </div>
      </div>

      {!champ && saved && !planning && (planOpen ? (
        <div className="race-plan inline">
          <h3>Plan for simulating it</h3>
          <SeasonPlan seasonId={s.id} eventId={next.id} onSaved={planSaved} />
        </div>
      ) : !saved.set ? (
        <div className="plan-prompt">
          <span><b>No plan yet.</b> <span className="muted">Simulated without one, the team races as it sees fit.</span></span>
          <button className="secondary" onClick={() => setPlanOpen(true)}>Plan it</button>
          <button className="link" onClick={leaveToTeam}>Leave it to the team</button>
        </div>
      ) : (
        <div className="plan-prompt set">
          <span><span className="muted">Plan:</span> {saved.summary}{saved.leaderId ? `, for ${saved.riders.find((r) => r.id === saved.leaderId)?.name ?? 'the leader'}` : ''}</span>
          <button className="link" onClick={() => setPlanOpen(true)}>Change</button>
        </div>
      ))}

      {planning && squad && (
        <div className="race-plan inline">
          <h3>Race plan</h3>
          <PlanForm riders={pickedRiders as unknown as app.RiderInfo[]} points={squad.points as director.PlanPoint[]} value={plan} onChange={setPlan} />
        </div>
      )}

      {!squad ? (
        <div className="empty-state">Loading the squad…</div>
      ) : (
        <>
          {squad.championship ? (
            <div className="squad-count">
              <b>{picked.length ? `${picked.length} of our riders called up` : 'None of our riders called up'}</b>
              <span className="muted">
                {next.category === 'worlds'
                  ? 'National teams: the best eight nations by their riders\' points this year send eight riders, the next seven six, then four, two and one, picked for the course.'
                  : 'One race in every nation with at least three riders in the peloton, ridden in trade teams. The winners wear their national jersey for a year.'}
              </span>
            </div>
          ) : (
            <>
              <div className="squad-count">
                <b>Squad {picked.length} of {squad.size}</b>
                <span className="muted">Riders sorted by how well the race suits them. Click a rider to pick or drop him.</span>
              </div>
              <PromisesFor hub={hub} eventId={next.id} picked={picked} riders={squad.riders} />
            </>
          )}
          <div className="squad-wrap">
            <table className="squad">
              <thead>
                <tr>
                  <th aria-label="Picked" />
                  <th>Rider</th>
                  <th title="How well the race suits him, against the field">Suits the race</th>
                  <th className="num" title="Seasonal form on the day (100% = at his peak)">Form</th>
                  <th className="num" title="Threshold kept with his recent racing load and any injury he's coming back from (100% = fresh)">Fresh</th>
                  <th className="num">Morale</th>
                  <th className="num">Days</th>
                  <th>Next in his programme</th>
                </tr>
              </thead>
              <tbody>
                {squad.riders.map((r) => {
                  const on = picked.includes(r.id)
                  const full = !on && picked.length >= squad.size
                  return (
                    <tr
                      key={r.id}
                      className={`${on ? 'picked' : ''}${r.available ? '' : ' unavailable'}${full && r.available ? ' full' : ''}`}
                      onClick={() => r.available && !squad.championship && toggle(r.id)}
                      aria-selected={on}
                    >
                      <td><span className={`pick-mark${on ? ' on' : ''}`} aria-hidden="true">{on && <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3.4" strokeLinecap="round" strokeLinejoin="round"><path d="m5 12 5 5 9-10" /></svg>}</span></td>
                      <td className="rider-cell" title={ratingsTitle(r)}>
                        <RiderLink id={r.id} name={r.name} seasonId={sid} bold /> <ChampionJersey title={r.title} />
                        <small className="sub">{r.age} · {r.specialty}{(!r.available || squad.championship) && r.why && <span className="why"> · {r.why}</span>}</small>
                      </td>
                      <td><FitBar fit={r.fit} /></td>
                      <td className={`num${r.formPct < 98 ? ' warn' : ''}`}>{r.formPct.toFixed(0)}%</td>
                      <td className={`num${r.loadPct < 98 ? ' warn' : ''}`}>{r.loadPct.toFixed(0)}%</td>
                      <td className={`num${r.morale < 45 ? ' warn' : ''}`}>{Math.round(r.morale)}</td>
                      <td className="num">{r.raceDays}</td>
                      <td className="programme-cell">{r.programme.filter((p) => p !== next.name).slice(0, 3).join(', ') || <span className="muted">—</span>}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </>
      )}
    </section>
  )
}

/** A raced event's result: the top ten (or final GC), our riders, stage winners. */
function RaceSummary({ hub, eventId, onClose }: { hub: app.SeasonHub; eventId: number; onClose: () => void }) {
  const [rows, setRows] = useState<app.SeasonResultRow[] | null>(null)
  useEffect(() => {
    App.GetSeasonEventResults(hub.season.id, eventId).then(setRows)
  }, [hub.season.id, eventId])
  const e = hub.events.find((x) => x.id === eventId)
  if (!e || !rows) return null
  const finals = rows.filter((r) => r.kind !== 'stage')
  const top = finals.filter((r) => r.position <= 10)
  const ours = finals.filter((r) => r.mine && r.position > 10).slice(0, 4)
  return (
    <section className="card race-summary">
      <div className="card-head">
        <h2>{e.name}{e.days > 1 ? ': final GC' : ''}</h2>
        <button className="link" onClick={onClose}>Close</button>
      </div>
      <p className="muted small">
        {e.mine ? <>Our best: <span className="mine-result">{e.mine}</span></> : 'No top results for us'}
        {e.points > 0 && ` · ${e.points} points`}
      </p>
      <EventResults rows={[...top, ...ours, ...rows.filter((r) => r.kind === 'stage')]} />
    </section>
  )
}

function FitBar({ fit }: { fit: number }) {
  const w = Math.max(0, Math.min(100, ((fit + 1) / 4) * 100))
  const word = fit >= 2 ? 'ideal' : fit >= 1 ? 'good' : fit >= 0 ? 'fair' : 'poor'
  return (
    <span className="fit" title={`${fit.toFixed(1)} σ above the field`}>
      <span className="fitbar"><i style={{ width: `${w}%` }} className={fit >= 2 ? 'top' : fit >= 1 ? 'good' : ''} /></span>
      <span className="fit-word">{word}</span>
    </span>
  )
}

function TeamTable({ rows, mineRow }: { rows: app.StandingRow[]; mineRow?: app.StandingRow }) {
  const shown = mineRow && !rows.some((r) => r.mine) ? [...rows, mineRow] : rows
  return (
    <table className="standings">
      <tbody>
        {shown.map((t) => (
          <tr key={t.team} className={t.mine ? 'mine' : ''}>
            <td className="pos">{t.pos}</td>
            <td><Jersey team={t.team} /> {t.team}</td>
            <td className="num">{t.points}</td>
            <td className="num muted wins">{t.wins} {t.wins === 1 ? 'win' : 'wins'}</td>
          </tr>
        ))}
        {shown.length === 0 && <tr><td className="muted">No points yet.</td></tr>}
      </tbody>
    </table>
  )
}

function Calendar({ hub, reload }: { hub: app.SeasonHub; reload: () => Promise<void> }) {
  const [open, setOpen] = useState<number | null>(null)
  const [planFor, setPlanFor] = useState<number | null>(null)
  const [rows, setRows] = useState<app.SeasonResultRow[]>([])
  const show = async (e: app.SeasonEventInfo) => {
    if (!e.done) return
    if (open === e.id) {
      setOpen(null)
      return
    }
    setRows(await App.GetSeasonEventResults(hub.season.id, e.id))
    setOpen(e.id)
  }
  return (
    <section className="card">
      <h2>{hub.season.phase === 'offseason' ? `${hub.season.year - 1} calendar` : `${hub.season.year} calendar`}</h2>
      <ul className="calendar">
        {hub.events.map((e) => (
          <li key={e.id} className={`${e.done ? 'done' : ''}${hub.next?.id === e.id ? ' next' : ''}`}>
            <div className="cal-line">
              <button className="cal-row" onClick={() => show(e)} disabled={!e.done}>
                <span className="cal-date">{eventDates(e)}</span>
                <span className="race-name">{e.name}</span>
                <CategoryBadge category={e.category} />
                <span className="muted cal-podium">{e.done ? e.podium.join(' · ') : hub.next?.id === e.id ? 'next' : ''}</span>
                <span className="mine-result">{e.mine}{e.points > 0 ? ` · ${e.points} pts` : ''}</span>
              </button>
              {e.plannable && (
                <button className={`cal-plan${e.planned ? ' set' : ''}`} onClick={() => setPlanFor(planFor === e.id ? null : e.id)}
                  title={e.planned ? 'You have a plan for it: change it' : 'Plan how the team races it when simulated'}>
                  {e.planned ? 'Planned' : 'Plan'}
                </button>
              )}
            </div>
            {open === e.id && <EventResults rows={rows} />}
            {planFor === e.id && (
              <div className="race-plan inline">
                <SeasonPlan seasonId={hub.season.id} eventId={e.id} onSaved={async () => { setPlanFor(null); await reload() }} />
              </div>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}

function EventResults({ rows }: { rows: app.SeasonResultRow[] }) {
  const finals = rows.filter((r) => r.kind !== 'stage')
  const stages = Array.from(new Set(rows.filter((r) => r.kind === 'stage').map((r) => r.stage)))
  return (
    <div className="event-results">
      <table>
        <tbody>
          {finals.map((r) => (
            <tr key={`${r.kind}-${r.riderId}`} className={r.mine ? 'mine' : ''}>
              <td className="pos">{r.position}</td>
              <td>{r.name}</td>
              <td className="muted"><Jersey team={r.team} /> {r.team}</td>
              <td className="num">{r.position === 1 ? '' : `+${formatGap(r.gap)}`}</td>
              <td className="num muted">{r.points ? `${r.points} pts` : ''}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {stages.length > 0 && (
        <ul className="stage-wins">
          {stages.map((st) => {
            const win = rows.find((r) => r.kind === 'stage' && r.stage === st && r.position === 1)
            const ours = rows.filter((r) => r.kind === 'stage' && r.stage === st && r.mine && r.position <= 10)
            return (
              <li key={st}>
                <span className="muted">Stage {st}</span> {win?.name}
                {ours.length > 0 && <span className="mine-result"> · us: {ours.map((o) => `${ordinal(o.position)} ${o.name}`).join(', ')}</span>}
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}

function Team({ hub, reload }: { hub: app.SeasonHub; reload: () => Promise<void> }) {
  const sid = useSeasonId()
  const [roster, setRoster] = useState<app.SeasonRiderInfo[]>([])
  const load = useCallback(async () => setRoster(await App.GetSeasonRoster(hub.season.id)), [hub.season.id])
  useEffect(() => {
    load()
  }, [load])
  const year = hub.season.year
  const [planFor, setPlanFor] = useState<number | null>(null)
  return (
    <>
    {planFor !== null && <RiderPlanCard seasonId={hub.season.id} riderId={planFor} onClose={() => { setPlanFor(null); load() }} />}
    <section className="card">
      <h2>{hub.season.team}: {roster.length} riders · wages {money(roster.reduce((a, r) => a + r.salary, 0))}</h2>
      <div className="roster-wrap">
        <table className="roster">
          <thead>
            <tr>
              <th>Rider</th>
              <th className="num" title="Threshold power and per kg">Power</th>
              <th title="Peak sprint power, punch (short climbs), cobbles, endurance: each against the riders of the season">Strengths</th>
              <th title="Racing days, points and wins this season">Season</th>
              <th title="Morale (0–100)">Morale</th>
              <th>Programme</th>
              <th className="num">Contract</th>
            </tr>
          </thead>
          <tbody>
            {roster.map((r) => (
              <tr key={r.id}>
                <td>
                  <RiderLink id={r.id} name={r.name} seasonId={sid} bold /> <ChampionJersey title={r.title} />
                  <small className="sub">{r.age} · {r.specialty}{r.scout && <> · <span title={`Projected threshold at 26: ${r.peakLo.toFixed(2)}–${r.peakHi.toFixed(2)} W/kg`}>{r.scout.toLowerCase()} potential</span></>}</small>
                  {r.injury ? (
                    <small className="sub injury">{capitalise(r.injury)}: out until {dayMonth(r.injuredUntil)}</small>
                  ) : r.detrain >= 0.01 ? (
                    <small className="sub injury-back" title="Back from injury or illness: below his best for a few weeks">Back from injury, {Math.round(r.detrain * 100)}% below his best</small>
                  ) : null}
                </td>
                <td className="num">{r.ftp} W<small className="sub">{r.wkg.toFixed(2)} W/kg</small></td>
                <td>
                  <span className="strengths">
                    <Strength label="Spr" value={(r.sprintW - 900) / 9} title={`Sprint ${r.sprintW} W`} />
                    <Strength label="Pun" value={r.punch} title={`Punch ${r.punch}`} />
                    <Strength label="Cob" value={r.handling} title={`Cobbles ${r.handling}`} />
                    <Strength label="End" value={r.endurance} title={`Endurance ${r.endurance}`} />
                  </span>
                </td>
                <td className="season-cell">{r.raceDays} days{r.points ? ` · ${r.points} pts` : ''}{r.wins ? <b> · {r.wins} {r.wins === 1 ? 'win' : 'wins'}</b> : ''}</td>
                <td className={r.morale < 45 ? 'warn' : ''}>{Math.round(r.morale)}</td>
                <td className="programme-cell">
                  <button className="link" onClick={() => setPlanFor(r.id)} title="Choose his races and the ones he peaks for">
                    {r.programme.length ? r.programme.join(', ') : 'No races planned'}
                  </button>
                </td>
                <td className={`num${r.contractEnd <= year && !r.nextTeam ? ' warn' : ''}`}>
                  {r.nextTeam ? (r.nextTeam === hub.season.team ? `renewed${r.contractEnd > year ? ` to ${r.contractEnd}` : ''}` : `→ ${r.nextTeam}`) : `to ${r.contractEnd}`}
                  <small className="sub">{money(r.salary)}</small>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="muted small">Click a rider's programme to choose his races and the ones he peaks for. A race's squad can still change on the overview before it starts.</p>
      <button className="link" onClick={() => { load(); reload() }}>Refresh</button>
    </section>
    </>
  )
}

/** The money: this year's budget and wages, next year's commitments and
 * the board's budget, every rider's salary and contract. */
function Finances({ hub, openTab, reload }: { hub: app.SeasonHub; openTab: (t: Tab) => void; reload: () => Promise<void> }) {
  const s = hub.season
  const offseason = s.phase === 'offseason'
  const [roster, setRoster] = useState<app.SeasonRiderInfo[]>([])
  useEffect(() => {
    App.GetSeasonRoster(s.id).then(setRoster)
  }, [s.id])
  const room = s.budget - hub.wages
  const nextBudget = offseason ? s.budget : hub.projectedBudget
  const nextRoom = nextBudget - hub.nextCommitted
  const year = s.year
  const sorted = [...roster].sort((a, b) => b.salary - a.salary)
  const expiring = roster.filter((r) => r.contractEnd <= year && !r.nextTeam)
  const leaving = roster.filter((r) => r.nextTeam && r.nextTeam !== s.team)
  const line = (label: string, value: string, note?: string, warn?: boolean) => (
    <div className="fin-line">
      <span>{label}</span>
      <b className={warn ? 'warn' : ''}>{value}</b>
      {note && <small className="muted">{note}</small>}
    </div>
  )
  return (
    <div className="finances">
      <div className="fin-grid">
        <section className="card">
          <h2>{offseason ? `${year} (starting)` : `This year, ${year}`}</h2>
          {line('Wage budget', money(s.budget), 'what you may spend on salaries')}
          {line('From the sponsor', money(s.sponsor), `the title sponsor's part, under contract to ${s.sponsorUntil}; the board gives the rest`)}
          {line('Wages', money(hub.wages), `${hub.roster} riders under contract now, and ${money(hub.staff)} for the staff`, hub.wages > s.budget)}
          {line('Room', money(room), room < 0 ? 'over budget' : offseason ? 'to sign free agents now' : 'unused this year', room < 0)}
        </section>
        {!offseason && (
          <section className="card">
            <h2>Next year, {year + 1}</h2>
            {line('Budget (projected)', money(nextBudget), "set at the year's end: the board's part and the sponsor's, as things stand")}
            {line("Board's part", money(nextBudget - hub.projectedSponsor), `${Math.round(hub.confidence)}% confidence: 90% of this year's at none, 105% at full, level at about 67%`)}
            {line("Sponsor's part", money(hub.projectedSponsor), hub.sponsorLeaves
              ? `${Math.round(hub.satisfaction)}% satisfied and its contract ends: it would leave, a new sponsor pays a quarter less`
              : `${Math.round(hub.satisfaction)}% satisfied: 88% of this year's at none, 106% at full, level at about 67%${s.sponsorUntil === year ? '; it renews at 50% or more' : ''}`, hub.sponsorLeaves)}
            {line('Committed', money(hub.nextCommitted), `${hub.nextRiders} riders under contract or signed for ${year + 1}, and the staff`, hub.nextCommitted > nextBudget)}
            {line('Room to sign', money(nextRoom), nextRoom < 0 ? 'over the projected budget' : `for renewals and signings (${expiring.length} of your riders still to renew)`, nextRoom < 0)}
            <div className="actions">
              <button className="secondary" onClick={() => openTab('contracts')}>Contracts and transfers</button>
            </div>
          </section>
        )}
      </div>
      <Staff seasonId={s.id} reload={reload} />
      <section className="card">
        <h2>Salaries</h2>
        <table className="roster">
          <thead>
            <tr>
              <th>Rider</th>
              <th className="num">Salary</th>
              <th>Contract</th>
              <th>Next year</th>
            </tr>
          </thead>
          <tbody>
            {sorted.map((r) => (
              <tr key={r.id}>
                <td>{r.name}<small className="sub">{r.age} · {r.specialty}</small></td>
                <td className="num">{money(r.salary)}</td>
                <td className={r.contractEnd <= year && !r.nextTeam ? 'warn' : ''}>to {r.contractEnd}</td>
                <td>
                  {r.nextTeam
                    ? r.nextTeam === s.team ? `renewed at ${money(r.nextSalary)}` : `leaves for ${r.nextTeam}`
                    : r.contractEnd > year ? money(r.salary) : <span className="muted">out of contract</span>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {leaving.length > 0 && <p className="muted small">{leaving.length} {leaving.length === 1 ? 'rider has' : 'riders have'} signed elsewhere for next year.</p>}
      </section>
    </div>
  )
}

/** One rider's races to come: which he rides and which he peaks for. */
/** The coach, the doctor and the directeur sportif: who holds each role, what
 *  he does for the team, and who could take it (once a year per role). */
function Staff({ seasonId, reload }: { seasonId: number; reload: () => Promise<void> }) {
  const [roles, setRoles] = useState<app.StaffRole[]>([])
  const [open, setOpen] = useState('')
  const [msg, setMsg] = useState('')
  const load = () => App.GetSeasonStaff(seasonId).then(setRoles)
  useEffect(() => {
    load()
  }, [seasonId])
  const hire = async (role: string, name: string) => {
    const why = await App.HireSeasonStaff(seasonId, role, name)
    setMsg(why)
    if (!why) {
      setOpen('')
      await load()
      await reload()
    }
  }
  return (
    <section className="card">
      <h2>Staff</h2>
      <p className="muted small">Paid from the same budget as the riders. A rating of 50 is what an average team has. Each role can change once a year.</p>
      {msg && <p className="warn small">{msg}</p>}
      <table className="roster staff">
        <thead>
          <tr>
            <th>Role</th>
            <th>Name</th>
            <th className="num">Rating</th>
            <th className="num">Salary</th>
            <th>Effect</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {roles.map((r) => (
            <Fragment key={r.role}>
              <tr>
                <td>{r.title}</td>
                <td>{r.current.name}<small className="sub">{r.current.nationality}</small></td>
                <td className="num">{r.current.rating}</td>
                <td className="num">{money(r.current.salary)}</td>
                <td className="muted">{r.effect}</td>
                <td className="num">
                  {r.changed
                    ? <span className="muted small">changed this year</span>
                    : <button className="secondary" onClick={() => { setMsg(''); setOpen(open === r.role ? '' : r.role) }}>{open === r.role ? 'Close' : 'Replace'}</button>}
                </td>
              </tr>
              {open === r.role && r.candidates.map((c) => (
                <tr key={c.name} className="candidate">
                  <td />
                  <td>{c.name}<small className="sub">{c.nationality}</small></td>
                  <td className="num">{c.rating}</td>
                  <td className="num">{money(c.salary)}</td>
                  <td className="muted">{c.rating > r.current.rating ? 'better' : c.rating < r.current.rating ? 'worse' : 'the same'}, {c.salary >= r.current.salary ? '+' : '−'}{money(Math.abs(c.salary - r.current.salary))} a year</td>
                  <td className="num"><button className="primary" onClick={() => hire(r.role, c.name)}>Hire</button></td>
                </tr>
              ))}
            </Fragment>
          ))}
        </tbody>
      </table>
    </section>
  )
}

function RiderPlanCard({ seasonId, riderId, onClose }: { seasonId: number; riderId: number; onClose: () => void }) {
  const [plan, setPlan] = useState<app.RiderPlanInfo | null>(null)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const load = useCallback(async () => setPlan(await App.GetRiderPlan(seasonId, riderId)), [seasonId, riderId])
  useEffect(() => {
    load()
  }, [load])
  if (!plan) return <section className="card"><div className="empty-state">Loading his programme…</div></section>

  const peaks = plan.events.filter((e) => e.peak).map((e) => e.event.id)
  const planned = plan.events.filter((e) => e.planned).map((e) => e.event.id)
  const save = async (nextPlanned: number[], nextPeaks: number[]) => {
    setSaving(true)
    setError('')
    try {
      await App.SetRiderPlan(seasonId, riderId, nextPlanned, nextPeaks)
      await load()
    } catch (e) {
      const msg = String(e)
      setError(msg.charAt(0).toUpperCase() + msg.slice(1) + '.')
    } finally {
      setSaving(false)
    }
  }
  const toggleRide = (id: number) =>
    save(planned.includes(id) ? planned.filter((x) => x !== id) : [...planned, id], peaks)
  const togglePeak = (id: number) => {
    if (!peaks.includes(id) && peaks.length >= plan.maxPeaks) {
      setError(`He can peak for ${plan.maxPeaks} races at most: drop one first.`)
      return
    }
    save(planned, peaks.includes(id) ? peaks.filter((x) => x !== id) : [...peaks, id])
  }
  const days = plan.events.filter((e) => e.planned).reduce((a, e) => a + e.event.days, 0)
  const change = async (call: () => Promise<void>) => {
    setSaving(true)
    setError('')
    try {
      await call()
      await load()
    } catch (e) {
      const msg = String(e)
      setError(msg.charAt(0).toUpperCase() + msg.slice(1) + '.')
    } finally {
      setSaving(false)
    }
  }
  const toggleCamp = (eventId: number, kind: 'altitude' | 'recon', on: boolean) => change(() => App.SetRiderCamp(seasonId, riderId, eventId, kind, on))
  const toggleLead = (eventId: number, on: boolean) => change(() => App.SetRiderLead(seasonId, riderId, eventId, on))
  const dev = plan.development
  const races = (n: number) => `${n} ${n === 1 ? 'race' : 'races'}`

  return (
    <section className="card rider-plan">
      <div className="card-head">
        <h2>{plan.name}'s programme</h2>
        <button className="secondary" onClick={onClose}>Done</button>
      </div>
      <p className="muted small">
        {plan.specialty} · {days} race days planned ·{' '}
        {peaks.length ? `peaks for ${peaks.length} of ${plan.maxPeaks}` : 'peaks as a ' + plan.specialty.toLowerCase() + ' does (pick up to ' + plan.maxPeaks + ' targets to change it)'}.
        Form is his threshold on the day against his peak: about two weeks either side of a target he's close to his best, far from all of them about 4% down.
      </p>
      <p className="muted small">
        Training camps before a race: three weeks at altitude, timed so he's about 1.5% stronger at the race and for a couple of weeks around it (up to 3 a year);
        or a recon of its roads a few days before, so he descends and handles its cobbles and gravel better there. He races nothing while he's away.
      </p>
      {dev && (
        <p className="small development">
          At {dev.age} he's still growing. This year so far: {dev.raceDays} WorldTour race days
          {dev.leads > 0 && `, led ${races(dev.leads)}`}
          {dev.top10s > 0 && `, top 10 in ${races(dev.top10s)}`}: <strong>{Math.round(100 * dev.factor)}%</strong> of a normal year's growth.
          <span className="muted"> Racing (up to 50 days), leading the team and top-10 finishes help; more than 70 race days hold back a rider of 22 or under.</span>
        </p>
      )}
      {error && <div className="reply no">{error}</div>}
      <div className="roster-wrap">
        <table className="roster plan">
          <thead>
            <tr>
              <th>Race</th>
              <th>Dates</th>
              <th className="num" title="Seasonal form on the day (100% = at his peak)">Form</th>
              <th title="He rides it">Rides</th>
              <th title="He peaks for it">Peak</th>
              <th title="He leads the team there (one leader a race)">Lead</th>
              <th className="num" title="Riders the team has planned for it, of the squad size">Squad</th>
              <th title="Three weeks at altitude before it: stronger at the race">Altitude</th>
              <th title="A few days riding its roads before it: better on its descents and rough roads">Recon</th>
            </tr>
          </thead>
          <tbody>
            {plan.events.map((p) => {
              const full = !p.planned && p.squad >= p.size
              return (
                <tr key={p.event.id} className={p.planned ? 'picked' : ''}>
                  <td>{p.event.name} <CategoryBadge category={p.event.category} /></td>
                  <td className="muted">{eventDates(p.event)}</td>
                  <td className={`num${p.formPct < 98 ? ' warn' : ''}`}>{p.formPct.toFixed(0)}%</td>
                  <td>
                    {p.championship ? (
                      <span className="muted small" title="His nation picks the riders">nation picks</span>
                    ) : p.away && !p.planned ? (
                      <span className="muted small" title="He's away at a camp then">at {p.away.replace(/^an? /, '')}</span>
                    ) : (
                      <input type="checkbox" checked={p.planned} disabled={saving} title={full ? 'The squad is full: take someone out first' : ''} onChange={() => toggleRide(p.event.id)} />
                    )}
                  </td>
                  <td><input type="checkbox" checked={p.peak} disabled={saving} onChange={() => togglePeak(p.event.id)} /></td>
                  <td>
                    {!p.championship && <input type="checkbox" checked={p.lead} disabled={saving || !p.planned}
                      title={!p.planned ? 'He has to ride it first' : p.leadBy ? `${p.leadBy} leads: this makes him the leader instead` : 'The team rides for him'}
                      onChange={() => toggleLead(p.event.id, !p.lead)} />}
                    {p.leadBy && !p.lead && <span className="muted small"> {p.leadBy.split(' ').slice(-1)[0]}</span>}
                  </td>
                  <td className={`num${full ? ' muted' : ''}`}>{p.championship ? '—' : `${p.squad}/${p.size}`}</td>
                  <td><input type="checkbox" checked={p.altitude} disabled={saving} onChange={() => toggleCamp(p.event.id, 'altitude', !p.altitude)} /></td>
                  <td><input type="checkbox" checked={p.recon} disabled={saving} onChange={() => toggleCamp(p.event.id, 'recon', !p.recon)} /></td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </section>
  )
}

/** A small strength bar (rating 0–100). */
function Strength({ label, value, title }: { label: string; value: number; title: string }) {
  const w = Math.max(0, Math.min(100, value))
  return (
    <span className="strength" title={title}>
      <span className="strength-label">{label}</span>
      <span className="strength-track"><i style={{ width: `${w}%` }} /></span>
    </span>
  )
}

function Standings({ hub }: { hub: app.SeasonHub }) {
  const sid = useSeasonId()
  return (
    <div className="season-cols">
      <section className="card">
        <h2>Riders</h2>
        <table className="standings">
          <tbody>
            {hub.riders.map((r) => (
              <tr key={r.riderId} className={r.mine ? 'mine' : ''}>
                <td className="pos">{r.pos}</td>
                <td><RiderLink id={r.riderId} name={r.name} seasonId={sid} /></td>
                <td className="muted"><Jersey team={r.team} /> {r.team}</td>
                <td className="num">{r.points}</td>
                <td className="num muted wins">{r.wins} {r.wins === 1 ? 'win' : 'wins'}</td>
              </tr>
            ))}
            {hub.riders.length === 0 && <tr><td className="muted">No points yet.</td></tr>}
          </tbody>
        </table>
      </section>
      <section className="card">
        <h2>Teams</h2>
        <TeamTable rows={hub.teams} />
      </section>
      <Managers seasonId={sid} />
    </div>
  )
}

/** Who runs each team, strongest first: its manager and its staff. */
function Managers({ seasonId }: { seasonId: number }) {
  const [rows, setRows] = useState<app.ManagerRow[]>([])
  useEffect(() => {
    App.GetSeasonManagers(seasonId).then(setRows)
  }, [seasonId])
  return (
    <section className="card">
      <h2>Managers</h2>
      <p className="muted small">Teams by the strength of their riders. A manager whose team finishes well below that two years running, or once by a lot, is sacked.</p>
      <table className="standings">
        <thead>
          <tr><th>Team</th><th>Manager</th><th className="num">Since</th><th className="num" title="Reputation">Rep.</th><th className="num" title="The staff's average rating (50: average)">Staff</th></tr>
        </thead>
        <tbody>
          {rows.map((m) => (
            <tr key={m.team} className={m.player ? 'mine' : ''}>
              <td><i className="team-bar" style={{ background: teamColor(m.team) }} />{m.team}</td>
              <td>{m.name || <span className="muted">vacant</span>}</td>
              <td className="num">{m.name ? m.since : ''}</td>
              <td className="num">{m.name ? Math.round(m.reputation) : ''}</td>
              <td className="num">{m.staff || ''}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  )
}

/** Renewals and signings (in the season: riders whose contracts end, for
 * next year; in the off-season: free agents, joining now). */
function Contracts({ hub, reload }: { hub: app.SeasonHub; reload: () => Promise<void> }) {
  const s = hub.season
  const offseason = s.phase === 'offseason'
  const [roster, setRoster] = useState<app.SeasonRiderInfo[]>([])
  const [market, setMarket] = useState<app.SeasonRiderInfo[]>([])
  const [reply, setReply] = useState<{ ok: boolean; message: string } | null>(null)
  const [filter, setFilter] = useState('')
  const load = useCallback(async () => {
    const [r, m] = await Promise.all([App.GetSeasonRoster(s.id), App.GetSeasonMarket(s.id)])
    setRoster(r)
    setMarket(m)
  }, [s.id])
  useEffect(() => {
    load()
  }, [load])

  const offer = async (r: app.SeasonRiderInfo, salary: number, years: number): Promise<OfferAnswer> => {
    let res: OfferAnswer
    try {
      res = await App.OfferContract(s.id, r.id, salary, years)
    } catch (e) {
      res = { ok: false, pending: false, message: `The offer failed: ${e}` }
    }
    // A signing shows above the tables (his row goes); any other answer
    // shows on his row.
    setReply(res.ok ? res : null)
    if (res.ok || res.pending) {
      await load()
      await reload()
    }
    return res
  }
  const withdraw = async (r: app.SeasonRiderInfo) => {
    await App.WithdrawOffer(s.id, r.id)
    setReply({ ok: true, message: `Offer to ${r.name} withdrawn.` })
    await load()
    await reload()
  }
  const autoRenew = async () => {
    const lines = await App.AutoRenewContracts(s.id)
    setReply({ ok: true, message: lines.length ? lines.join(' ') : 'Nobody to renew.' })
    await load()
    await reload()
  }

  const expiring = roster.filter((r) => r.contractEnd <= s.year && !r.nextTeam)
  const shown = market.filter((r) => !r.prospect && (!filter || r.specialty === filter))
  const prospects = market.filter((r) => r.prospect)

  return (
    <div className="contracts">
      {reply && <div className={`reply ${reply.ok ? 'ok' : 'no'}`}>{reply.message}</div>}
      {!offseason && (
        <section className="card">
          <div className="card-head">
            <h2>Your riders out of contract after {s.year} ({expiring.length})</h2>
            {expiring.length > 0 && <button className="secondary" onClick={autoRenew}>Renew the best (assistant)</button>}
          </div>
          <p className="muted small">
            Next year: {money(hub.nextCommitted)} committed for {hub.nextRiders} riders{hub.offersOpen > 0 && <>, and {money(hub.offersOut)} in open offers to {hub.offersOpen}</>}; budget {money(s.budget)} (next year's follows the board's verdict).{' '}
            {hub.transferOpen
              ? 'Other teams are bidding for riders out of contract: a courted rider weighs every offer and decides on his day; an offer well ahead of the rest signs at once. Riders nobody signs leave at the end of the year.'
              : 'Until 1 August only you can talk to them: a rider other teams would want asks more to renew before they can bid. Riders you don\'t renew leave at the end of the year.'}
          </p>
          <OfferTable riders={expiring} onOffer={offer} onWithdraw={withdraw} action="Renew" />
        </section>
      )}
      <section className="card">
        <div className="card-head">
          <h2>{offseason ? 'Free agents (join now)' : `Other teams' riders out of contract after ${s.year} (join next year)`}</h2>
          <select value={filter} onChange={(e) => setFilter(e.target.value)}>
            <option value="">All types</option>
            {['Climber', 'Puncheur', 'Cobbles', 'Sprinter', 'All-rounder'].map((t) => <option key={t} value={t}>{t}</option>)}
          </select>
        </div>
        <p className="muted small">
          {offseason
            ? 'They sign at their asking salary or more if you have the budget and a place (30 riders at most).'
            : <>Riders the other teams didn't renew. {hub.transferOpen ? 'The transfer period is open:' : <b>They can agree to join from 1 August (the transfer period):</b>} they consider offers at their asking salary or more, if you have the budget and a place (30 riders at most); those other teams are bidding for decide on their day. Leaving a team they want 15% more, and 3% more again for each place your team ranks below theirs.</>}
        </p>
        <OfferTable riders={shown} onOffer={offer} onWithdraw={withdraw} action="Sign" showTeam />
      </section>
      {!offseason && (
        <section className="card">
          <div className="card-head">
            <h2>Prospects: under-23 riders turning pro in {s.year + 1} ({prospects.length})</h2>
          </div>
          <p className="muted small">
            Next year's neo-pros. {hub.transferOpen ? 'Sign them now for next year:' : <b>Teams can sign them for next year from 1 August:</b>} the AI teams snap up some of the best that day, the stronger teams more often. Their potential is the scout's estimate, rougher for the youngest. Those nobody signs turn pro as free agents.
          </p>
          <OfferTable riders={[...prospects].sort((a, b) => b.peakWkg - a.peakWkg)} onOffer={offer} onWithdraw={withdraw} action="Sign" />
        </section>
      )}
    </div>
  )
}

type OfferAnswer = { ok: boolean; pending: boolean; message: string }

/** "2027-09-04" → "4 Sep". */
function dayMonth(iso: string): string {
  return new Date(`${iso}T00:00:00Z`).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', timeZone: 'UTC' })
}

function OfferTable({ riders, onOffer, onWithdraw, action, showTeam }: {
  riders: app.SeasonRiderInfo[]
  onOffer: (r: app.SeasonRiderInfo, salary: number, years: number) => Promise<OfferAnswer>
  onWithdraw: (r: app.SeasonRiderInfo) => void
  action: string
  showTeam?: boolean
}) {
  if (riders.length === 0) return <div className="empty-state">Nobody.</div>
  return (
    <table className="roster market">
      <thead>
        <tr>
          <th>Rider</th>
          <th>Age</th>
          <th>Type</th>
          {showTeam && <th>Team</th>}
          <th>W/kg</th>
          <th title="The scout's view of a young rider (25 and under): his potential and the threshold W/kg he should reach by 26, with its range">Potential</th>
          <th title="How highly the market rates him (his best races)">Rating</th>
          <th>Pts</th>
          <th>Now</th>
          <th title="The least he'll consider from your team. Before 1 August your own riders ask more the more other teams would want them.">Asks</th>
          <th>Offer</th>
        </tr>
      </thead>
      <tbody>
        {riders.map((r) => (
          <OfferRow key={r.id} r={r} onOffer={onOffer} onWithdraw={onWithdraw} action={action} showTeam={showTeam} />
        ))}
      </tbody>
    </table>
  )
}

function OfferRow({ r, onOffer, onWithdraw, action, showTeam }: {
  r: app.SeasonRiderInfo
  onOffer: (r: app.SeasonRiderInfo, salary: number, years: number) => Promise<OfferAnswer>
  onWithdraw: (r: app.SeasonRiderInfo) => void
  action: string
  showTeam?: boolean
}) {
  const sid = useSeasonId()
  const offers = r.offers ?? []
  const mine = offers.find((o) => o.mine)
  const [salary, setSalary] = useState(mine?.salary ?? r.ask)
  const [years, setYears] = useState(mine?.years ?? 2)
  const [answer, setAnswer] = useState<OfferAnswer | null>(null)
  const cols = showTeam ? 11 : 10
  return (
    <>
    <tr>
      <td title={ratingsTitle(r)}><RiderLink id={r.id} name={r.name} seasonId={sid} bold /></td>
      <td>{r.age}</td>
      <td className="muted">{r.specialty}</td>
      {showTeam && <td className="muted">{r.team ? <><Jersey team={r.team} /> {r.team}</> : 'free'}</td>}
      <td>{r.wkg.toFixed(2)}</td>
      <td><PotentialCell r={r} /></td>
      <td><FitBar fit={r.value} /></td>
      <td>{r.points || ''}</td>
      <td className="muted">{r.salary ? money(r.salary) : ''}</td>
      <td>{money(r.ask)}</td>
      <td className="offer">
        <input type="number" min={100} step={50} value={salary} onChange={(e) => setSalary(Number(e.target.value))} title="Salary (thousand euro a year)" />
        <select value={years} onChange={(e) => setYears(Number(e.target.value))} title="Years">
          {[1, 2, 3, 4].map((y) => <option key={y} value={y}>{y} yr</option>)}
        </select>
        <button className="secondary" onClick={async () => setAnswer(await onOffer(r, salary, years))}>{mine ? 'Raise' : action}</button>
      </td>
    </tr>
    {answer && !answer.ok && (
      <tr className="offer-answer">
        <td colSpan={cols}><div className={`reply ${answer.pending ? 'ok' : 'no'}`}>{answer.message}</div></td>
      </tr>
    )}
    {offers.length > 0 && (
      <tr className="offer-answer">
        <td colSpan={cols}>
          <div className="market-offers">
            <span className="muted">Decides by <b>{dayMonth(r.decideBy)}</b>. Offers, the one he rates best first:</span>
            <ol>
              {offers.map((o, i) => (
                <li key={o.team} className={o.mine ? 'mine' : ''}>
                  <span className="offer-rank">{i + 1}.</span>
                  {o.mine ? <b>Your offer</b> : <><Jersey team={o.team} /> {o.team}</>} <b>{money(o.salary)}</b> · {o.years} yr
                </li>
              ))}
            </ol>
            {mine && <button className="link" onClick={() => onWithdraw(r)}>Withdraw</button>}
          </div>
        </td>
      </tr>
    )}
    </>
  )
}

/** A young rider's scouted potential: grade and projected peak W/kg. */
function PotentialCell({ r }: { r: app.SeasonRiderInfo }) {
  if (!r.scout) return <span className="muted">—</span>
  return (
    <span className={`potential ${r.scout.toLowerCase()}`} title={`Projected threshold at 26: ${r.peakWkg.toFixed(2)} W/kg (${r.peakLo.toFixed(2)}–${r.peakHi.toFixed(2)}). The scout is surer of older riders and of his own team's.`}>
      <b>{r.scout}</b>
      <small>{r.peakLo.toFixed(1)}–{r.peakHi.toFixed(1)} W/kg</small>
    </span>
  )
}

/** History: the team's years and awards, records, the hall of fame and each
 * race's honour roll (real winners before the save began, then the save's). */
function History({ hub }: { hub: app.SeasonHub }) {
  const sid = hub.season.id
  const [h, setH] = useState<app.HistoryInfo | null>(null)
  const [cat, setCat] = useState('')
  useEffect(() => {
    App.GetSeasonHistory(sid).then(setH)
  }, [sid])
  if (!h) return <div className="empty-state">Loading the history…</div>
  const who = (id: number, name: string) => (id ? <RiderLink id={id} name={name} seasonId={sid} /> : <span>{name}</span>)
  const rolls = h.rolls.filter((r) => !cat || r.category === cat)
  return (
    <div className="history">
      <section className="card">
        <h2>Your career, year by year</h2>
        <table className="roster history-years">
          <thead>
            <tr><th>Year</th><th>Team</th><th className="num">Team ranking</th><th className="num">Points</th><th className="num">Wins</th><th>Best result</th></tr>
          </thead>
          <tbody>
            {h.years.map((y) => (
              <tr key={y.year}>
                <td><b>{y.year}</b>{!y.done && <span className="muted"> (so far)</span>}</td>
                <td><i className="team-bar" style={{ background: teamColor(y.team) }} />{y.team}{y.outcome && y.outcome !== 'stayed' && <small className="sub">{y.outcome}</small>}</td>
                <td className="num">{y.teamRank ? `${y.teamRank} of ${y.teams}` : '—'}</td>
                <td className="num">{y.points}</td>
                <td className="num">{y.wins}</td>
                <td>{y.bestResult || <span className="muted">—</span>}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {h.years.filter((y) => y.awards.length > 0).map((y) => (
          <div key={y.year} className="awards">
            <h3>{y.year} awards{!y.done && ' so far'}</h3>
            <ul>
              {y.awards.map((a) => (
                <li key={a.title} className={a.mine ? 'mine' : ''}>
                  <span className="award-title">{a.title}</span>
                  {a.name ? who(a.riderId, a.name) : <b>{a.team}</b>}
                  {a.name && <span className="muted"> · {a.team}</span>}
                  <span className="muted"> · {a.detail}</span>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </section>

      <div className="history-grid">
        <section className="card">
          <h2>Records</h2>
          <ul className="records">
            {h.records.map((r) => (
              <li key={r.title}>
                <span className="award-title">{r.title}</span>
                {who(r.riderId, r.holder)} <b>{r.value}</b>
                <span className="muted"> · {r.detail}</span>
              </li>
            ))}
          </ul>
        </section>
        <section className="card">
          <h2>Hall of fame</h2>
          <p className="muted small">Wins since {h.startYear}, and real wins of these races before it (from {h.startYear - 10}).</p>
          <table className="roster fame">
            <thead>
              <tr><th>Rider</th><th className="num" title="Grand Tours">GT</th><th className="num">Monuments</th><th className="num" title="Other races and stage races">Other</th><th className="num">Stages</th></tr>
            </thead>
            <tbody>
              {h.fame.map((f) => (
                <tr key={`${f.riderId}-${f.name}`}>
                  <td>{who(f.riderId, f.name)}{f.team && <span className="muted"> · {f.team}</span>}</td>
                  <td className="num">{f.grandTours || ''}</td>
                  <td className="num">{f.monuments || ''}</td>
                  <td className="num">{f.otherWins || ''}</td>
                  <td className="num">{f.stageWins || ''}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      </div>

      <section className="card">
        <div className="card-head">
          <h2>Honour rolls</h2>
          <select value={cat} onChange={(e) => setCat(e.target.value)}>
            <option value="">All races</option>
            <option value="grandtour">Grand Tours</option>
            <option value="monument">Monuments</option>
            <option value="classic">Classics</option>
            <option value="weeklong">Week-long races</option>
            <option value="worlds">World championships</option>
          </select>
        </div>
        <p className="muted small">Winners in your save, then the real winners before {h.startYear} (in grey) where we have them.</p>
        <div className="rolls">
          {rolls.map((r) => (
            <div key={r.event} className="roll">
              <h3>{r.event}</h3>
              {r.winners.length === 0 ? <div className="muted small">Not raced yet.</div> : (
                <ol>
                  {r.winners.slice(0, 12).map((w) => (
                    <li key={w.year} className={w.real ? 'real' : w.team === hub.season.team ? 'mine' : ''}>
                      <span className="roll-year">{w.year}</span>
                      {who(w.riderId, w.name)}
                      {w.team && <span className="muted"> · {w.team}</span>}
                    </li>
                  ))}
                </ol>
              )}
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}

export default SeasonHub

function capitalise(s: string): string {
  const t = s.replace(/^an? /, '')
  return t.charAt(0).toUpperCase() + t.slice(1)
}
