export namespace app {
	
	export class AwardInfo {
	    title: string;
	    name: string;
	    team: string;
	    riderId: number;
	    detail: string;
	    mine: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AwardInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.riderId = source["riderId"];
	        this.detail = source["detail"];
	        this.mine = source["mine"];
	    }
	}
	export class CourseInfo {
	    id: number;
	    name: string;
	    distance: number;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new CourseInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.distance = source["distance"];
	        this.type = source["type"];
	    }
	}
	export class CurvePoint {
	    seconds: number;
	    wkg: number;
	    watts: number;
	    wkgP10: number;
	    wkgP50: number;
	    wkgP90: number;
	    wP10: number;
	    wP50: number;
	    wP90: number;
	    pctWkg: number;
	    pctW: number;
	
	    static createFrom(source: any = {}) {
	        return new CurvePoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.seconds = source["seconds"];
	        this.wkg = source["wkg"];
	        this.watts = source["watts"];
	        this.wkgP10 = source["wkgP10"];
	        this.wkgP50 = source["wkgP50"];
	        this.wkgP90 = source["wkgP90"];
	        this.wP10 = source["wP10"];
	        this.wP50 = source["wP50"];
	        this.wP90 = source["wP90"];
	        this.pctWkg = source["pctWkg"];
	        this.pctW = source["pctW"];
	    }
	}
	export class DevelopmentInfo {
	    age: number;
	    raceDays: number;
	    leads: number;
	    top10s: number;
	    factor: number;
	
	    static createFrom(source: any = {}) {
	        return new DevelopmentInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.age = source["age"];
	        this.raceDays = source["raceDays"];
	        this.leads = source["leads"];
	        this.top10s = source["top10s"];
	        this.factor = source["factor"];
	    }
	}
	export class FameInfo {
	    riderId: number;
	    name: string;
	    team: string;
	    grandTours: number;
	    monuments: number;
	    otherWins: number;
	    stageWins: number;
	    real: number;
	
	    static createFrom(source: any = {}) {
	        return new FameInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.riderId = source["riderId"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.grandTours = source["grandTours"];
	        this.monuments = source["monuments"];
	        this.otherWins = source["otherWins"];
	        this.stageWins = source["stageWins"];
	        this.real = source["real"];
	    }
	}
	export class GCStanding {
	    position: number;
	    riderName: string;
	    team: string;
	    totalTime: number;
	    gap: number;
	
	    static createFrom(source: any = {}) {
	        return new GCStanding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.position = source["position"];
	        this.riderName = source["riderName"];
	        this.team = source["team"];
	        this.totalTime = source["totalTime"];
	        this.gap = source["gap"];
	    }
	}
	export class YearInfo {
	    year: number;
	    team: string;
	    outcome: string;
	    teamRank: number;
	    teams: number;
	    points: number;
	    wins: number;
	    bestResult: string;
	    done: boolean;
	    awards: AwardInfo[];
	
	    static createFrom(source: any = {}) {
	        return new YearInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.team = source["team"];
	        this.outcome = source["outcome"];
	        this.teamRank = source["teamRank"];
	        this.teams = source["teams"];
	        this.points = source["points"];
	        this.wins = source["wins"];
	        this.bestResult = source["bestResult"];
	        this.done = source["done"];
	        this.awards = this.convertValues(source["awards"], AwardInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RecordInfo {
	    title: string;
	    holder: string;
	    riderId: number;
	    value: number;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new RecordInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.holder = source["holder"];
	        this.riderId = source["riderId"];
	        this.value = source["value"];
	        this.detail = source["detail"];
	    }
	}
	export class HonourInfo {
	    year: number;
	    riderId: number;
	    name: string;
	    team: string;
	    real: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HonourInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.riderId = source["riderId"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.real = source["real"];
	    }
	}
	export class HonourRollInfo {
	    event: string;
	    category: string;
	    winners: HonourInfo[];
	
	    static createFrom(source: any = {}) {
	        return new HonourRollInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event = source["event"];
	        this.category = source["category"];
	        this.winners = this.convertValues(source["winners"], HonourInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HistoryInfo {
	    startYear: number;
	    rolls: HonourRollInfo[];
	    fame: FameInfo[];
	    records: RecordInfo[];
	    years: YearInfo[];
	
	    static createFrom(source: any = {}) {
	        return new HistoryInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.startYear = source["startYear"];
	        this.rolls = this.convertValues(source["rolls"], HonourRollInfo);
	        this.fame = this.convertValues(source["fame"], FameInfo);
	        this.records = this.convertValues(source["records"], RecordInfo);
	        this.years = this.convertValues(source["years"], YearInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class RiderInfo {
	    id: number;
	    name: string;
	    team: string;
	    nationality: string;
	    weight: number;
	    ftp: number;
	    sprint: number;
	    climbing: number;
	    tt: number;
	    descending: number;
	    endurance: number;
	    handling: number;
	    recovery: number;
	    punch: number;
	    repeatability: number;
	
	    static createFrom(source: any = {}) {
	        return new RiderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.nationality = source["nationality"];
	        this.weight = source["weight"];
	        this.ftp = source["ftp"];
	        this.sprint = source["sprint"];
	        this.climbing = source["climbing"];
	        this.tt = source["tt"];
	        this.descending = source["descending"];
	        this.endurance = source["endurance"];
	        this.handling = source["handling"];
	        this.recovery = source["recovery"];
	        this.punch = source["punch"];
	        this.repeatability = source["repeatability"];
	    }
	}
	export class InteractiveSessionInfo {
	    sessionId: string;
	    raceId: number;
	    stageRaceId: number;
	    controlledTeam: string;
	    allRiders: RiderInfo[];
	    teamRiders: RiderInfo[];
	
	    static createFrom(source: any = {}) {
	        return new InteractiveSessionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.raceId = source["raceId"];
	        this.stageRaceId = source["stageRaceId"];
	        this.controlledTeam = source["controlledTeam"];
	        this.allRiders = this.convertValues(source["allRiders"], RiderInfo);
	        this.teamRiders = this.convertValues(source["teamRiders"], RiderInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class JobInfo {
	    team: string;
	    rank: number;
	    budget: number;
	    riders: number;
	    expected: number;
	
	    static createFrom(source: any = {}) {
	        return new JobInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.team = source["team"];
	        this.rank = source["rank"];
	        this.budget = source["budget"];
	        this.riders = source["riders"];
	        this.expected = source["expected"];
	    }
	}
	export class ManagerRow {
	    team: string;
	    name: string;
	    since: number;
	    reputation: number;
	    staff: number;
	    player: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ManagerRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.team = source["team"];
	        this.name = source["name"];
	        this.since = source["since"];
	        this.reputation = source["reputation"];
	        this.staff = source["staff"];
	        this.player = source["player"];
	    }
	}
	export class MarketOffer {
	    team: string;
	    salary: number;
	    years: number;
	    mine: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MarketOffer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.team = source["team"];
	        this.salary = source["salary"];
	        this.years = source["years"];
	        this.mine = source["mine"];
	    }
	}
	export class MountainsStanding {
	    position: number;
	    riderName: string;
	    team: string;
	    points: number;
	    gap: number;
	
	    static createFrom(source: any = {}) {
	        return new MountainsStanding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.position = source["position"];
	        this.riderName = source["riderName"];
	        this.team = source["team"];
	        this.points = source["points"];
	        this.gap = source["gap"];
	    }
	}
	export class NewsInfo {
	    date: string;
	    text: string;
	    mine: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NewsInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.text = source["text"];
	        this.mine = source["mine"];
	    }
	}
	export class ObjectiveInfo {
	    text: string;
	    kind: string;
	    target: number;
	    current: number;
	    met: boolean;
	    decided: boolean;
	    excused: boolean;
	    sponsor: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ObjectiveInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.kind = source["kind"];
	        this.target = source["target"];
	        this.current = source["current"];
	        this.met = source["met"];
	        this.decided = source["decided"];
	        this.excused = source["excused"];
	        this.sponsor = source["sponsor"];
	    }
	}
	export class OfferReply {
	    ok: boolean;
	    pending: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new OfferReply(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.pending = source["pending"];
	        this.message = source["message"];
	    }
	}
	export class PalmaresInfo {
	    year: number;
	    event: string;
	    what: string;
	    real: boolean;
	    major: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PalmaresInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.event = source["event"];
	        this.what = source["what"];
	        this.real = source["real"];
	        this.major = source["major"];
	    }
	}
	export class SeasonEventInfo {
	    id: number;
	    kind: string;
	    refId: number;
	    name: string;
	    category: string;
	    start: string;
	    end: string;
	    days: number;
	    done: boolean;
	    podium: string[];
	    mine: string;
	    points: number;
	    planned: boolean;
	    plannable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SeasonEventInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.refId = source["refId"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.days = source["days"];
	        this.done = source["done"];
	        this.podium = source["podium"];
	        this.mine = source["mine"];
	        this.points = source["points"];
	        this.planned = source["planned"];
	        this.plannable = source["plannable"];
	    }
	}
	export class PlanEventInfo {
	    event: SeasonEventInfo;
	    planned: boolean;
	    peak: boolean;
	    formPct: number;
	    squad: number;
	    size: number;
	    altitude: boolean;
	    recon: boolean;
	    away: string;
	    lead: boolean;
	    leadBy: string;
	    championship: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlanEventInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event = this.convertValues(source["event"], SeasonEventInfo);
	        this.planned = source["planned"];
	        this.peak = source["peak"];
	        this.formPct = source["formPct"];
	        this.squad = source["squad"];
	        this.size = source["size"];
	        this.altitude = source["altitude"];
	        this.recon = source["recon"];
	        this.away = source["away"];
	        this.lead = source["lead"];
	        this.leadBy = source["leadBy"];
	        this.championship = source["championship"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PointsStanding {
	    position: number;
	    riderName: string;
	    team: string;
	    points: number;
	    gap: number;
	
	    static createFrom(source: any = {}) {
	        return new PointsStanding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.position = source["position"];
	        this.riderName = source["riderName"];
	        this.team = source["team"];
	        this.points = source["points"];
	        this.gap = source["gap"];
	    }
	}
	export class ProfileRiderRef {
	    id: number;
	    name: string;
	    team: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileRiderRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.team = source["team"];
	    }
	}
	export class ProfileStat {
	    key: string;
	    label: string;
	    value: number;
	    pct: number;
	    about: string;
	    unit: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.value = source["value"];
	        this.pct = source["pct"];
	        this.about = source["about"];
	        this.unit = source["unit"];
	    }
	}
	export class RaceInfo {
	    id: number;
	    name: string;
	    courseId: number;
	    courseName: string;
	    raceType: string;
	    date: string;
	    distance: number;
	    temperature: number;
	    windSpeed: number;
	
	    static createFrom(source: any = {}) {
	        return new RaceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.courseId = source["courseId"];
	        this.courseName = source["courseName"];
	        this.raceType = source["raceType"];
	        this.date = source["date"];
	        this.distance = source["distance"];
	        this.temperature = source["temperature"];
	        this.windSpeed = source["windSpeed"];
	    }
	}
	export class RacePlan {
	    leaderId: number;
	    break: string;
	    hardOn: string[];
	    attackOn: string;
	
	    static createFrom(source: any = {}) {
	        return new RacePlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leaderId = source["leaderId"];
	        this.break = source["break"];
	        this.hardOn = source["hardOn"];
	        this.attackOn = source["attackOn"];
	    }
	}
	export class SquadRider {
	    id: number;
	    name: string;
	    team: string;
	    nationality: string;
	    weight: number;
	    ftp: number;
	    sprint: number;
	    climbing: number;
	    tt: number;
	    descending: number;
	    endurance: number;
	    handling: number;
	    recovery: number;
	    punch: number;
	    repeatability: number;
	    age: number;
	    specialty: string;
	    wkg: number;
	    sprintW: number;
	    value: number;
	    salary: number;
	    contractEnd: number;
	    nextTeam: string;
	    nextSalary: number;
	    morale: number;
	    load: number;
	    raceDays: number;
	    points: number;
	    wins: number;
	    programme: string[];
	    ask: number;
	    scout: string;
	    peakWkg: number;
	    peakLo: number;
	    peakHi: number;
	    prospect: boolean;
	    offers: MarketOffer[];
	    decideBy: string;
	    injury: string;
	    injuredUntil: string;
	    detrain: number;
	    title: string;
	    nation: string;
	    fit: number;
	    teamRank: number;
	    loadPct: number;
	    formPct: number;
	    planned: boolean;
	    available: boolean;
	    why: string;
	
	    static createFrom(source: any = {}) {
	        return new SquadRider(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.nationality = source["nationality"];
	        this.weight = source["weight"];
	        this.ftp = source["ftp"];
	        this.sprint = source["sprint"];
	        this.climbing = source["climbing"];
	        this.tt = source["tt"];
	        this.descending = source["descending"];
	        this.endurance = source["endurance"];
	        this.handling = source["handling"];
	        this.recovery = source["recovery"];
	        this.punch = source["punch"];
	        this.repeatability = source["repeatability"];
	        this.age = source["age"];
	        this.specialty = source["specialty"];
	        this.wkg = source["wkg"];
	        this.sprintW = source["sprintW"];
	        this.value = source["value"];
	        this.salary = source["salary"];
	        this.contractEnd = source["contractEnd"];
	        this.nextTeam = source["nextTeam"];
	        this.nextSalary = source["nextSalary"];
	        this.morale = source["morale"];
	        this.load = source["load"];
	        this.raceDays = source["raceDays"];
	        this.points = source["points"];
	        this.wins = source["wins"];
	        this.programme = source["programme"];
	        this.ask = source["ask"];
	        this.scout = source["scout"];
	        this.peakWkg = source["peakWkg"];
	        this.peakLo = source["peakLo"];
	        this.peakHi = source["peakHi"];
	        this.prospect = source["prospect"];
	        this.offers = this.convertValues(source["offers"], MarketOffer);
	        this.decideBy = source["decideBy"];
	        this.injury = source["injury"];
	        this.injuredUntil = source["injuredUntil"];
	        this.detrain = source["detrain"];
	        this.title = source["title"];
	        this.nation = source["nation"];
	        this.fit = source["fit"];
	        this.teamRank = source["teamRank"];
	        this.loadPct = source["loadPct"];
	        this.formPct = source["formPct"];
	        this.planned = source["planned"];
	        this.available = source["available"];
	        this.why = source["why"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RacePlanInfo {
	    eventId: number;
	    name: string;
	    kind: string;
	    set: boolean;
	    leaderId: number;
	    aim: string;
	    break: string;
	    hardOn: string[];
	    attackOn: string;
	    points: director.PlanPoint[];
	    riders: SquadRider[];
	    summary: string;
	
	    static createFrom(source: any = {}) {
	        return new RacePlanInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eventId = source["eventId"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.set = source["set"];
	        this.leaderId = source["leaderId"];
	        this.aim = source["aim"];
	        this.break = source["break"];
	        this.hardOn = source["hardOn"];
	        this.attackOn = source["attackOn"];
	        this.points = this.convertValues(source["points"], director.PlanPoint);
	        this.riders = this.convertValues(source["riders"], SquadRider);
	        this.summary = source["summary"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RacePlanInput {
	    leaderId: number;
	    aim: string;
	    break: string;
	    hardOn: string[];
	    attackOn: string;
	
	    static createFrom(source: any = {}) {
	        return new RacePlanInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leaderId = source["leaderId"];
	        this.aim = source["aim"];
	        this.break = source["break"];
	        this.hardOn = source["hardOn"];
	        this.attackOn = source["attackOn"];
	    }
	}
	export class SimulationResult {
	    position: number;
	    riderId: number;
	    riderName: string;
	    team: string;
	    time: number;
	    gap: number;
	    handling: number;
	
	    static createFrom(source: any = {}) {
	        return new SimulationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.position = source["position"];
	        this.riderId = source["riderId"];
	        this.riderName = source["riderName"];
	        this.team = source["team"];
	        this.time = source["time"];
	        this.gap = source["gap"];
	        this.handling = source["handling"];
	    }
	}
	export class RaceResults {
	    raceId: number;
	    raceName: string;
	    results: SimulationResult[];
	
	    static createFrom(source: any = {}) {
	        return new RaceResults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.raceId = source["raceId"];
	        this.raceName = source["raceName"];
	        this.results = this.convertValues(source["results"], SimulationResult);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class RiderPlanInfo {
	    riderId: number;
	    name: string;
	    specialty: string;
	    maxPeaks: number;
	    events: PlanEventInfo[];
	    development?: DevelopmentInfo;
	
	    static createFrom(source: any = {}) {
	        return new RiderPlanInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.riderId = source["riderId"];
	        this.name = source["name"];
	        this.specialty = source["specialty"];
	        this.maxPeaks = source["maxPeaks"];
	        this.events = this.convertValues(source["events"], PlanEventInfo);
	        this.development = this.convertValues(source["development"], DevelopmentInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RiderProfile {
	    id: number;
	    name: string;
	    team: string;
	    age: number;
	    specialty: string;
	    fieldSize: number;
	    field: string;
	    curve: CurvePoint[];
	    physical: ProfileStat[];
	    ratings: ProfileStat[];
	    palmares: PalmaresInfo[];
	
	    static createFrom(source: any = {}) {
	        return new RiderProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.age = source["age"];
	        this.specialty = source["specialty"];
	        this.fieldSize = source["fieldSize"];
	        this.field = source["field"];
	        this.curve = this.convertValues(source["curve"], CurvePoint);
	        this.physical = this.convertValues(source["physical"], ProfileStat);
	        this.ratings = this.convertValues(source["ratings"], ProfileStat);
	        this.palmares = this.convertValues(source["palmares"], PalmaresInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class StandingRow {
	    pos: number;
	    riderId: number;
	    name: string;
	    team: string;
	    points: number;
	    wins: number;
	    mine: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StandingRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pos = source["pos"];
	        this.riderId = source["riderId"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.points = source["points"];
	        this.wins = source["wins"];
	        this.mine = source["mine"];
	    }
	}
	export class WishInfo {
	    id: number;
	    kind: string;
	    status: string;
	    riderId: number;
	    riderName: string;
	    otherId: number;
	    otherName: string;
	    eventId: number;
	    eventName: string;
	    eventDate: string;
	    amount: number;
	    salary: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new WishInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.status = source["status"];
	        this.riderId = source["riderId"];
	        this.riderName = source["riderName"];
	        this.otherId = source["otherId"];
	        this.otherName = source["otherName"];
	        this.eventId = source["eventId"];
	        this.eventName = source["eventName"];
	        this.eventDate = source["eventDate"];
	        this.amount = source["amount"];
	        this.salary = source["salary"];
	        this.text = source["text"];
	    }
	}
	export class SeasonInfo {
	    id: number;
	    name: string;
	    team: string;
	    year: number;
	    startYear: number;
	    phase: string;
	    date: string;
	    budget: number;
	    sponsor: number;
	    sponsorUntil: number;
	
	    static createFrom(source: any = {}) {
	        return new SeasonInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.year = source["year"];
	        this.startYear = source["startYear"];
	        this.phase = source["phase"];
	        this.date = source["date"];
	        this.budget = source["budget"];
	        this.sponsor = source["sponsor"];
	        this.sponsorUntil = source["sponsorUntil"];
	    }
	}
	export class SeasonHub {
	    season: SeasonInfo;
	    wages: number;
	    staff: number;
	    nextCommitted: number;
	    offersOut: number;
	    offersOpen: number;
	    wishes: WishInfo[];
	    nextRiders: number;
	    roster: number;
	    confidence: number;
	    objectives: ObjectiveInfo[];
	    events: SeasonEventInfo[];
	    next?: SeasonEventInfo;
	    riders: StandingRow[];
	    teams: StandingRow[];
	    news: NewsInfo[];
	    yearOver: boolean;
	    transferOpen: boolean;
	    projectedBudget: number;
	    satisfaction: number;
	    projectedSponsor: number;
	    sponsorLeaves: boolean;
	    reputation: number;
	    jobSecurity: string;
	    sacked: boolean;
	    jobs: JobInfo[];
	
	    static createFrom(source: any = {}) {
	        return new SeasonHub(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.season = this.convertValues(source["season"], SeasonInfo);
	        this.wages = source["wages"];
	        this.staff = source["staff"];
	        this.nextCommitted = source["nextCommitted"];
	        this.offersOut = source["offersOut"];
	        this.offersOpen = source["offersOpen"];
	        this.wishes = this.convertValues(source["wishes"], WishInfo);
	        this.nextRiders = source["nextRiders"];
	        this.roster = source["roster"];
	        this.confidence = source["confidence"];
	        this.objectives = this.convertValues(source["objectives"], ObjectiveInfo);
	        this.events = this.convertValues(source["events"], SeasonEventInfo);
	        this.next = this.convertValues(source["next"], SeasonEventInfo);
	        this.riders = this.convertValues(source["riders"], StandingRow);
	        this.teams = this.convertValues(source["teams"], StandingRow);
	        this.news = this.convertValues(source["news"], NewsInfo);
	        this.yearOver = source["yearOver"];
	        this.transferOpen = source["transferOpen"];
	        this.projectedBudget = source["projectedBudget"];
	        this.satisfaction = source["satisfaction"];
	        this.projectedSponsor = source["projectedSponsor"];
	        this.sponsorLeaves = source["sponsorLeaves"];
	        this.reputation = source["reputation"];
	        this.jobSecurity = source["jobSecurity"];
	        this.sacked = source["sacked"];
	        this.jobs = this.convertValues(source["jobs"], JobInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SeasonResultRow {
	    kind: string;
	    stage: number;
	    position: number;
	    riderId: number;
	    name: string;
	    team: string;
	    gap: number;
	    points: number;
	    mine: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SeasonResultRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.stage = source["stage"];
	        this.position = source["position"];
	        this.riderId = source["riderId"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.gap = source["gap"];
	        this.points = source["points"];
	        this.mine = source["mine"];
	    }
	}
	export class SeasonRiderInfo {
	    id: number;
	    name: string;
	    team: string;
	    nationality: string;
	    weight: number;
	    ftp: number;
	    sprint: number;
	    climbing: number;
	    tt: number;
	    descending: number;
	    endurance: number;
	    handling: number;
	    recovery: number;
	    punch: number;
	    repeatability: number;
	    age: number;
	    specialty: string;
	    wkg: number;
	    sprintW: number;
	    value: number;
	    salary: number;
	    contractEnd: number;
	    nextTeam: string;
	    nextSalary: number;
	    morale: number;
	    load: number;
	    raceDays: number;
	    points: number;
	    wins: number;
	    programme: string[];
	    ask: number;
	    scout: string;
	    peakWkg: number;
	    peakLo: number;
	    peakHi: number;
	    prospect: boolean;
	    offers: MarketOffer[];
	    decideBy: string;
	    injury: string;
	    injuredUntil: string;
	    detrain: number;
	    title: string;
	    nation: string;
	
	    static createFrom(source: any = {}) {
	        return new SeasonRiderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.team = source["team"];
	        this.nationality = source["nationality"];
	        this.weight = source["weight"];
	        this.ftp = source["ftp"];
	        this.sprint = source["sprint"];
	        this.climbing = source["climbing"];
	        this.tt = source["tt"];
	        this.descending = source["descending"];
	        this.endurance = source["endurance"];
	        this.handling = source["handling"];
	        this.recovery = source["recovery"];
	        this.punch = source["punch"];
	        this.repeatability = source["repeatability"];
	        this.age = source["age"];
	        this.specialty = source["specialty"];
	        this.wkg = source["wkg"];
	        this.sprintW = source["sprintW"];
	        this.value = source["value"];
	        this.salary = source["salary"];
	        this.contractEnd = source["contractEnd"];
	        this.nextTeam = source["nextTeam"];
	        this.nextSalary = source["nextSalary"];
	        this.morale = source["morale"];
	        this.load = source["load"];
	        this.raceDays = source["raceDays"];
	        this.points = source["points"];
	        this.wins = source["wins"];
	        this.programme = source["programme"];
	        this.ask = source["ask"];
	        this.scout = source["scout"];
	        this.peakWkg = source["peakWkg"];
	        this.peakLo = source["peakLo"];
	        this.peakHi = source["peakHi"];
	        this.prospect = source["prospect"];
	        this.offers = this.convertValues(source["offers"], MarketOffer);
	        this.decideBy = source["decideBy"];
	        this.injury = source["injury"];
	        this.injuredUntil = source["injuredUntil"];
	        this.detrain = source["detrain"];
	        this.title = source["title"];
	        this.nation = source["nation"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SquadInfo {
	    event: SeasonEventInfo;
	    size: number;
	    riders: SquadRider[];
	    points: director.PlanPoint[];
	    race?: RaceInfo;
	    championship: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SquadInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event = this.convertValues(source["event"], SeasonEventInfo);
	        this.size = source["size"];
	        this.riders = this.convertValues(source["riders"], SquadRider);
	        this.points = this.convertValues(source["points"], director.PlanPoint);
	        this.race = this.convertValues(source["race"], RaceInfo);
	        this.championship = source["championship"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class StaffInfo {
	    name: string;
	    nationality: string;
	    rating: number;
	    salary: number;
	    hired: number;
	
	    static createFrom(source: any = {}) {
	        return new StaffInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.nationality = source["nationality"];
	        this.rating = source["rating"];
	        this.salary = source["salary"];
	        this.hired = source["hired"];
	    }
	}
	export class StaffRole {
	    role: string;
	    title: string;
	    current: StaffInfo;
	    effect: string;
	    changed: boolean;
	    candidates: StaffInfo[];
	
	    static createFrom(source: any = {}) {
	        return new StaffRole(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.title = source["title"];
	        this.current = this.convertValues(source["current"], StaffInfo);
	        this.effect = source["effect"];
	        this.changed = source["changed"];
	        this.candidates = this.convertValues(source["candidates"], StaffInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StageRaceInfo {
	    id: number;
	    name: string;
	    stageCount: number;
	    totalDistanceKm: number;
	
	    static createFrom(source: any = {}) {
	        return new StageRaceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.stageCount = source["stageCount"];
	        this.totalDistanceKm = source["totalDistanceKm"];
	    }
	}
	export class StageRaceStageInfo {
	    stageNumber: number;
	    raceId: number;
	    raceName: string;
	    courseName: string;
	    distanceKm: number;
	    raceType: string;
	    date: string;
	    restDayBefore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StageRaceStageInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stageNumber = source["stageNumber"];
	        this.raceId = source["raceId"];
	        this.raceName = source["raceName"];
	        this.courseName = source["courseName"];
	        this.distanceKm = source["distanceKm"];
	        this.raceType = source["raceType"];
	        this.date = source["date"];
	        this.restDayBefore = source["restDayBefore"];
	    }
	}
	
	export class ValidationResult {
	    testName: string;
	    passed: boolean;
	    correlation: number;
	    top10Accuracy: number;
	    timeGapMAE: number;
	    matchedRiders: number;
	    isRealRace: boolean;
	    details: string;
	
	    static createFrom(source: any = {}) {
	        return new ValidationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.testName = source["testName"];
	        this.passed = source["passed"];
	        this.correlation = source["correlation"];
	        this.top10Accuracy = source["top10Accuracy"];
	        this.timeGapMAE = source["timeGapMAE"];
	        this.matchedRiders = source["matchedRiders"];
	        this.isRealRace = source["isRealRace"];
	        this.details = source["details"];
	    }
	}
	
	
	export class YouthStanding {
	    position: number;
	    riderName: string;
	    team: string;
	    totalTime: number;
	    gap: number;
	
	    static createFrom(source: any = {}) {
	        return new YouthStanding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.position = source["position"];
	        this.riderName = source["riderName"];
	        this.team = source["team"];
	        this.totalTime = source["totalTime"];
	        this.gap = source["gap"];
	    }
	}

}

export namespace director {
	
	export class PlanPoint {
	    key: string;
	    label: string;
	    kind: string;
	    startKm: number;
	    lengthKm: number;
	    toGoKm: number;
	
	    static createFrom(source: any = {}) {
	        return new PlanPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.kind = source["kind"];
	        this.startKm = source["startKm"];
	        this.lengthKm = source["lengthKm"];
	        this.toGoKm = source["toGoKm"];
	    }
	}

}

export namespace simulation {
	
	export class ProfilePoint {
	    km: number;
	    elev: number;
	
	    static createFrom(source: any = {}) {
	        return new ProfilePoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.km = source["km"];
	        this.elev = source["elev"];
	    }
	}
	export class RouteSector {
	    name: string;
	    startKm: number;
	    lengthKm: number;
	    stars: number;
	    surface: string;
	
	    static createFrom(source: any = {}) {
	        return new RouteSector(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.startKm = source["startKm"];
	        this.lengthKm = source["lengthKm"];
	        this.stars = source["stars"];
	        this.surface = source["surface"];
	    }
	}
	export class RouteProfile {
	    totalKm: number;
	    points: ProfilePoint[];
	    sectors?: RouteSector[];
	
	    static createFrom(source: any = {}) {
	        return new RouteProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalKm = source["totalKm"];
	        this.points = this.convertValues(source["points"], ProfilePoint);
	        this.sectors = this.convertValues(source["sectors"], RouteSector);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

