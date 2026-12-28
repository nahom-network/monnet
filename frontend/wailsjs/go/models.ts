export namespace desktop {
	
	export class ConfigView {
	    closeToTray: boolean;
	    startMinimized: boolean;
	    launchAtLogin: boolean;
	    monthlyCapGb: number;
	    retentionDays: number;
	    theme: string;
	    captureDomains: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConfigView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.closeToTray = source["closeToTray"];
	        this.startMinimized = source["startMinimized"];
	        this.launchAtLogin = source["launchAtLogin"];
	        this.monthlyCapGb = source["monthlyCapGb"];
	        this.retentionDays = source["retentionDays"];
	        this.theme = source["theme"];
	        this.captureDomains = source["captureDomains"];
	    }
	}
	export class ActionResult {
	    ok: boolean;
	    message: string;
	    config: ConfigView;
	
	    static createFrom(source: any = {}) {
	        return new ActionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.config = this.convertValues(source["config"], ConfigView);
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
	export class AppRowView {
	    appKey: string;
	    app: string;
	    path: string;
	    rxBytes: number;
	    txBytes: number;
	    total: number;
	    share: number;
	    topIp: string;
	    topIpDomains: string[];
	    topIpBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new AppRowView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appKey = source["appKey"];
	        this.app = source["app"];
	        this.path = source["path"];
	        this.rxBytes = source["rxBytes"];
	        this.txBytes = source["txBytes"];
	        this.total = source["total"];
	        this.share = source["share"];
	        this.topIp = source["topIp"];
	        this.topIpDomains = source["topIpDomains"];
	        this.topIpBytes = source["topIpBytes"];
	    }
	}
	export class DomainCaptureView {
	    mode: string;
	    active: boolean;
	    enabled: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new DomainCaptureView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.active = source["active"];
	        this.enabled = source["enabled"];
	        this.error = source["error"];
	    }
	}
	export class SortOrderView {
	    value: number;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new SortOrderView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.label = source["label"];
	    }
	}
	export class RatePointView {
	    rx: number;
	    tx: number;
	
	    static createFrom(source: any = {}) {
	        return new RatePointView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rx = source["rx"];
	        this.tx = source["tx"];
	    }
	}
	export class LiveView {
	    rxPerSec: number;
	    txPerSec: number;
	    paused: boolean;
	    history: RatePointView[];
	    peak: number;
	
	    static createFrom(source: any = {}) {
	        return new LiveView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rxPerSec = source["rxPerSec"];
	        this.txPerSec = source["txPerSec"];
	        this.paused = source["paused"];
	        this.history = this.convertValues(source["history"], RatePointView);
	        this.peak = source["peak"];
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
	export class StatusView {
	    mode: string;
	    detail: string;
	    limited: boolean;
	    error: string;
	    shortMode: string;
	    state: string;
	    stateLabel: string;
	    sidebarText: string;
	    note: string;
	    starting: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StatusView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.detail = source["detail"];
	        this.limited = source["limited"];
	        this.error = source["error"];
	        this.shortMode = source["shortMode"];
	        this.state = source["state"];
	        this.stateLabel = source["stateLabel"];
	        this.sidebarText = source["sidebarText"];
	        this.note = source["note"];
	        this.starting = source["starting"];
	    }
	}
	export class Bootstrap {
	    version: string;
	    config: ConfigView;
	    status: StatusView;
	    live: LiveView;
	    dataPath: string;
	    dataDir: string;
	    configPath: string;
	    platform: string;
	    autostartPath: string;
	    today: string;
	    month: string;
	    sortOrders: SortOrderView[];
	    capture: DomainCaptureView;
	
	    static createFrom(source: any = {}) {
	        return new Bootstrap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.config = this.convertValues(source["config"], ConfigView);
	        this.status = this.convertValues(source["status"], StatusView);
	        this.live = this.convertValues(source["live"], LiveView);
	        this.dataPath = source["dataPath"];
	        this.dataDir = source["dataDir"];
	        this.configPath = source["configPath"];
	        this.platform = source["platform"];
	        this.autostartPath = source["autostartPath"];
	        this.today = source["today"];
	        this.month = source["month"];
	        this.sortOrders = this.convertValues(source["sortOrders"], SortOrderView);
	        this.capture = this.convertValues(source["capture"], DomainCaptureView);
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
	export class CapView {
	    capBytes: number;
	    used: number;
	    percent: number;
	    label: string;
	    state: string;
	    remaining: number;
	
	    static createFrom(source: any = {}) {
	        return new CapView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.capBytes = source["capBytes"];
	        this.used = source["used"];
	        this.percent = source["percent"];
	        this.label = source["label"];
	        this.state = source["state"];
	        this.remaining = source["remaining"];
	    }
	}
	
	export class SummaryView {
	    rxBytes: number;
	    txBytes: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new SummaryView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rxBytes = source["rxBytes"];
	        this.txBytes = source["txBytes"];
	        this.total = source["total"];
	    }
	}
	export class DailyData {
	    day: string;
	    label: string;
	    isToday: boolean;
	    canGoNext: boolean;
	    summary: SummaryView;
	    apps: AppRowView[];
	    appCount: number;
	    filteredCount: number;
	    topIp: string;
	    topIpDomains: string[];
	    topIpApp: string;
	    topIpBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.label = source["label"];
	        this.isToday = source["isToday"];
	        this.canGoNext = source["canGoNext"];
	        this.summary = this.convertValues(source["summary"], SummaryView);
	        this.apps = this.convertValues(source["apps"], AppRowView);
	        this.appCount = source["appCount"];
	        this.filteredCount = source["filteredCount"];
	        this.topIp = source["topIp"];
	        this.topIpDomains = source["topIpDomains"];
	        this.topIpApp = source["topIpApp"];
	        this.topIpBytes = source["topIpBytes"];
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
	export class DailyPointView {
	    day: number;
	    date: string;
	    rx: number;
	    tx: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyPointView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.date = source["date"];
	        this.rx = source["rx"];
	        this.tx = source["tx"];
	        this.total = source["total"];
	    }
	}
	
	export class ExportResult {
	    ok: boolean;
	    canceled: boolean;
	    path: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.canceled = source["canceled"];
	        this.path = source["path"];
	        this.message = source["message"];
	    }
	}
	
	export class RemoteRowView {
	    ip: string;
	    domains: string[];
	    rxBytes: number;
	    txBytes: number;
	    total: number;
	    share: number;
	    topApp: string;
	    apps: string[];
	    ports: string[];
	
	    static createFrom(source: any = {}) {
	        return new RemoteRowView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.domains = source["domains"];
	        this.rxBytes = source["rxBytes"];
	        this.txBytes = source["txBytes"];
	        this.total = source["total"];
	        this.share = source["share"];
	        this.topApp = source["topApp"];
	        this.apps = source["apps"];
	        this.ports = source["ports"];
	    }
	}
	export class MonthlyData {
	    month: string;
	    label: string;
	    isCurrent: boolean;
	    canGoNext: boolean;
	    summary: SummaryView;
	    apps: AppRowView[];
	    appCount: number;
	    filteredCount: number;
	    daily: DailyPointView[];
	    daysInMonth: number;
	    elapsedDays: number;
	    average: number;
	    peakDayBytes: number;
	    topRemotes: RemoteRowView[];
	    remoteCount: number;
	    cap: CapView;
	
	    static createFrom(source: any = {}) {
	        return new MonthlyData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.label = source["label"];
	        this.isCurrent = source["isCurrent"];
	        this.canGoNext = source["canGoNext"];
	        this.summary = this.convertValues(source["summary"], SummaryView);
	        this.apps = this.convertValues(source["apps"], AppRowView);
	        this.appCount = source["appCount"];
	        this.filteredCount = source["filteredCount"];
	        this.daily = this.convertValues(source["daily"], DailyPointView);
	        this.daysInMonth = source["daysInMonth"];
	        this.elapsedDays = source["elapsedDays"];
	        this.average = source["average"];
	        this.peakDayBytes = source["peakDayBytes"];
	        this.topRemotes = this.convertValues(source["topRemotes"], RemoteRowView);
	        this.remoteCount = source["remoteCount"];
	        this.cap = this.convertValues(source["cap"], CapView);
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
	export class OverviewData {
	    day: string;
	    month: string;
	    dateLabel: string;
	    monthLabel: string;
	    summary: SummaryView;
	    live: LiveView;
	    status: StatusView;
	    cap: CapView;
	    topApps: AppRowView[];
	    topRemotes: RemoteRowView[];
	    appCount: number;
	    remoteCount: number;
	    monthTotal: number;
	
	    static createFrom(source: any = {}) {
	        return new OverviewData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.month = source["month"];
	        this.dateLabel = source["dateLabel"];
	        this.monthLabel = source["monthLabel"];
	        this.summary = this.convertValues(source["summary"], SummaryView);
	        this.live = this.convertValues(source["live"], LiveView);
	        this.status = this.convertValues(source["status"], StatusView);
	        this.cap = this.convertValues(source["cap"], CapView);
	        this.topApps = this.convertValues(source["topApps"], AppRowView);
	        this.topRemotes = this.convertValues(source["topRemotes"], RemoteRowView);
	        this.appCount = source["appCount"];
	        this.remoteCount = source["remoteCount"];
	        this.monthTotal = source["monthTotal"];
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
	
	
	export class RemotesData {
	    period: string;
	    periodId: string;
	    label: string;
	    periodTotal: number;
	    attributed: number;
	    attributedShare: number;
	    topIp: string;
	    topIpDomains: string[];
	    topIpApp: string;
	    topIpBytes: number;
	    uniqueCount: number;
	    remotes: RemoteRowView[];
	    filteredCount: number;
	    status: StatusView;
	
	    static createFrom(source: any = {}) {
	        return new RemotesData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.period = source["period"];
	        this.periodId = source["periodId"];
	        this.label = source["label"];
	        this.periodTotal = source["periodTotal"];
	        this.attributed = source["attributed"];
	        this.attributedShare = source["attributedShare"];
	        this.topIp = source["topIp"];
	        this.topIpDomains = source["topIpDomains"];
	        this.topIpApp = source["topIpApp"];
	        this.topIpBytes = source["topIpBytes"];
	        this.uniqueCount = source["uniqueCount"];
	        this.remotes = this.convertValues(source["remotes"], RemoteRowView);
	        this.filteredCount = source["filteredCount"];
	        this.status = this.convertValues(source["status"], StatusView);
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
	export class SettingsData {
	    config: ConfigView;
	    status: StatusView;
	    version: string;
	    dataPath: string;
	    configPath: string;
	    dataDir: string;
	    autostartPath: string;
	    platform: string;
	    capture: DomainCaptureView;
	
	    static createFrom(source: any = {}) {
	        return new SettingsData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], ConfigView);
	        this.status = this.convertValues(source["status"], StatusView);
	        this.version = source["version"];
	        this.dataPath = source["dataPath"];
	        this.configPath = source["configPath"];
	        this.dataDir = source["dataDir"];
	        this.autostartPath = source["autostartPath"];
	        this.platform = source["platform"];
	        this.capture = this.convertValues(source["capture"], DomainCaptureView);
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
	
	
	
	export class TickView {
	    live: LiveView;
	    status: StatusView;
	    paused: boolean;
	    capture: DomainCaptureView;
	
	    static createFrom(source: any = {}) {
	        return new TickView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.live = this.convertValues(source["live"], LiveView);
	        this.status = this.convertValues(source["status"], StatusView);
	        this.paused = source["paused"];
	        this.capture = this.convertValues(source["capture"], DomainCaptureView);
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

