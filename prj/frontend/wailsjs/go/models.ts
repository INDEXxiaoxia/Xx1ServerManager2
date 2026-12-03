export namespace main {
	
	export class AlertChannel {
	    ID: string;
	    Name: string;
	    Kind: string;
	    Address: string;
	    User: string;
	    Secret: string;
	    Recipient: string;
	
	    static createFrom(source: any = {}) {
	        return new AlertChannel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Kind = source["Kind"];
	        this.Address = source["Address"];
	        this.User = source["User"];
	        this.Secret = source["Secret"];
	        this.Recipient = source["Recipient"];
	    }
	}
	export class AlertOptions {
	    WidgetSize: string;
	    Interval: number;
	    Quiet: number;
	    Retry: boolean;
	    Widget: boolean;
	    Custom: boolean;
	    NormalImage: string;
	    AlarmImage: string;
	
	    static createFrom(source: any = {}) {
	        return new AlertOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.WidgetSize = source["WidgetSize"];
	        this.Interval = source["Interval"];
	        this.Quiet = source["Quiet"];
	        this.Retry = source["Retry"];
	        this.Widget = source["Widget"];
	        this.Custom = source["Custom"];
	        this.NormalImage = source["NormalImage"];
	        this.AlarmImage = source["AlarmImage"];
	    }
	}
	export class AlertRule {
	    ID: string;
	    Name: string;
	    Kind: string;
	    Metric: string;
	    Target: string;
	    Servers: string[];
	    Mounts: string[];
	    Channels: string[];
	    Threshold: number;
	    Count: number;
	    Enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AlertRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Kind = source["Kind"];
	        this.Metric = source["Metric"];
	        this.Target = source["Target"];
	        this.Servers = source["Servers"];
	        this.Mounts = source["Mounts"];
	        this.Channels = source["Channels"];
	        this.Threshold = source["Threshold"];
	        this.Count = source["Count"];
	        this.Enabled = source["Enabled"];
	    }
	}
	export class BackgroundPreview {
	    name: string;
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new BackgroundPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.data = source["data"];
	    }
	}
	export class UploadEntry {
	    local: string;
	    relative: string;
	    directory: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UploadEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.local = source["local"];
	        this.relative = source["relative"];
	        this.directory = source["directory"];
	    }
	}
	export class DropListing {
	    count: number;
	    items: UploadEntry[];
	
	    static createFrom(source: any = {}) {
	        return new DropListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.items = this.convertValues(source["items"], UploadEntry);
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
	export class ForwardConfig {
	    ID: string;
	    Name: string;
	    Server: string;
	    Kind: string;
	    Target: string;
	    Note: string;
	    Port: number;
	
	    static createFrom(source: any = {}) {
	        return new ForwardConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Server = source["Server"];
	        this.Kind = source["Kind"];
	        this.Target = source["Target"];
	        this.Note = source["Note"];
	        this.Port = source["Port"];
	    }
	}
	export class RecentVersion {
	    Tag: string;
	    Date: string;
	    Body: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Tag = source["Tag"];
	        this.Date = source["Date"];
	        this.Body = source["Body"];
	    }
	}
	export class TunnelProxyStatus {
	    Supported: boolean;
	    Follow: boolean;
	    Active: boolean;
	    Warning: string;
	
	    static createFrom(source: any = {}) {
	        return new TunnelProxyStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Supported = source["Supported"];
	        this.Follow = source["Follow"];
	        this.Active = source["Active"];
	        this.Warning = source["Warning"];
	    }
	}

}

export namespace models {
	
	export class AICommand {
	    command: string;
	    risk: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new AICommand(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.risk = source["risk"];
	        this.reason = source["reason"];
	    }
	}
	export class AIContext {
	    termId: string;
	    mode: string;
	    text: string;
	    lines: number;
	    bytes: number;
	    truncated: boolean;
	    dropped: boolean;
	    elided: boolean;
	    seqFrom: number;
	    seqTo: number;
	    empty: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AIContext(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.termId = source["termId"];
	        this.mode = source["mode"];
	        this.text = source["text"];
	        this.lines = source["lines"];
	        this.bytes = source["bytes"];
	        this.truncated = source["truncated"];
	        this.dropped = source["dropped"];
	        this.elided = source["elided"];
	        this.seqFrom = source["seqFrom"];
	        this.seqTo = source["seqTo"];
	        this.empty = source["empty"];
	    }
	}
	export class AIExecResult {
	    command: string;
	    exitCode: number;
	    output: string;
	    truncated: boolean;
	    status: string;
	    message: string;
	    elapsedMs: number;
	    risk: string;
	
	    static createFrom(source: any = {}) {
	        return new AIExecResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.exitCode = source["exitCode"];
	        this.output = source["output"];
	        this.truncated = source["truncated"];
	        this.status = source["status"];
	        this.message = source["message"];
	        this.elapsedMs = source["elapsedMs"];
	        this.risk = source["risk"];
	    }
	}
	export class AIRequest {
	    sessionId: string;
	    termId: string;
	    serverId: string;
	    text: string;
	    mode: string;
	    context: string;
	    lines: number;
	    selection: string;
	    maxRounds: number;
	    continueSession: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AIRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.termId = source["termId"];
	        this.serverId = source["serverId"];
	        this.text = source["text"];
	        this.mode = source["mode"];
	        this.context = source["context"];
	        this.lines = source["lines"];
	        this.selection = source["selection"];
	        this.maxRounds = source["maxRounds"];
	        this.continueSession = source["continueSession"];
	    }
	}
	export class AIResponse {
	    sessionId: string;
	    text: string;
	    commands: AICommand[];
	    context: AIContext;
	    model: string;
	    elapsedMs: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AIResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.text = source["text"];
	        this.commands = this.convertValues(source["commands"], AICommand);
	        this.context = this.convertValues(source["context"], AIContext);
	        this.model = source["model"];
	        this.elapsedMs = source["elapsedMs"];
	        this.truncated = source["truncated"];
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
	export class AISettings {
	    baseURL: string;
	    apiKey: string;
	    apiKeySet: boolean;
	    model: string;
	    maxRounds: number;
	    timeout: number;
	    contextLines: number;
	
	    static createFrom(source: any = {}) {
	        return new AISettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.baseURL = source["baseURL"];
	        this.apiKey = source["apiKey"];
	        this.apiKeySet = source["apiKeySet"];
	        this.model = source["model"];
	        this.maxRounds = source["maxRounds"];
	        this.timeout = source["timeout"];
	        this.contextLines = source["contextLines"];
	    }
	}
	export class AITestResult {
	    ok: boolean;
	    message: string;
	    latencyMs: number;
	    model: string;
	    endpoint: string;
	
	    static createFrom(source: any = {}) {
	        return new AITestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.latencyMs = source["latencyMs"];
	        this.model = source["model"];
	        this.endpoint = source["endpoint"];
	    }
	}
	export class CommandHistory {
	    id: number;
	    serverId: string;
	    serverName: string;
	    command: string;
	    status: string;
	    exitCode: number;
	    stdout: string;
	    stderr: string;
	    duration: number;
	    // Go type: time
	    createdAt: any;
	    source: string;
	    aiSessionId: string;
	
	    static createFrom(source: any = {}) {
	        return new CommandHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.serverId = source["serverId"];
	        this.serverName = source["serverName"];
	        this.command = source["command"];
	        this.status = source["status"];
	        this.exitCode = source["exitCode"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.duration = source["duration"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.source = source["source"];
	        this.aiSessionId = source["aiSessionId"];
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
	export class DirSizeItem {
	    path: string;
	    size: number;
	    method: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new DirSizeItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.method = source["method"];
	        this.error = source["error"];
	    }
	}
	export class DiskDirItem {
	    path: string;
	    sizeMB: number;
	    percent: number;
	    hasChildren: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DiskDirItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.sizeMB = source["sizeMB"];
	        this.percent = source["percent"];
	        this.hasChildren = source["hasChildren"];
	    }
	}
	export class DiskInfo {
	    mount: string;
	    device: string;
	    fstype: string;
	    totalMB: number;
	    usedMB: number;
	    availMB: number;
	    usage: number;
	    isPseudo: boolean;
	    isReadOnly: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DiskInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mount = source["mount"];
	        this.device = source["device"];
	        this.fstype = source["fstype"];
	        this.totalMB = source["totalMB"];
	        this.usedMB = source["usedMB"];
	        this.availMB = source["availMB"];
	        this.usage = source["usage"];
	        this.isPseudo = source["isPseudo"];
	        this.isReadOnly = source["isReadOnly"];
	    }
	}
	export class DrillResult {
	    items: DiskDirItem[];
	    partial: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new DrillResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], DiskDirItem);
	        this.partial = source["partial"];
	        this.note = source["note"];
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
	export class FileEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    mode: string;
	    modTime: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.mode = source["mode"];
	        this.modTime = source["modTime"];
	    }
	}
	export class Group {
	    id: string;
	    name: string;
	    description: string;
	    color: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Group(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.color = source["color"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class MonitorPoint {
	    id: number;
	    serverId: string;
	    cpuUsage: number;
	    memTotal: number;
	    memUsed: number;
	    memUsage: number;
	    diskTotal: number;
	    diskUsed: number;
	    diskUsage: number;
	    disks?: DiskInfo[];
	    netRx: number;
	    netTx: number;
	    // Go type: time
	    timestamp: any;
	
	    static createFrom(source: any = {}) {
	        return new MonitorPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.serverId = source["serverId"];
	        this.cpuUsage = source["cpuUsage"];
	        this.memTotal = source["memTotal"];
	        this.memUsed = source["memUsed"];
	        this.memUsage = source["memUsage"];
	        this.diskTotal = source["diskTotal"];
	        this.diskUsed = source["diskUsed"];
	        this.diskUsage = source["diskUsage"];
	        this.disks = this.convertValues(source["disks"], DiskInfo);
	        this.netRx = source["netRx"];
	        this.netTx = source["netTx"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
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
	export class PresetCommand {
	    id: string;
	    name: string;
	    command: string;
	    description: string;
	    category: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new PresetCommand(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.command = source["command"];
	        this.description = source["description"];
	        this.category = source["category"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class PresetPath {
	    id: string;
	    name: string;
	    path: string;
	    description: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new PresetPath(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.description = source["description"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class SearchResult {
	    root: string;
	    keyword: string;
	    recursive: boolean;
	    items: FileEntry[];
	    truncated: boolean;
	    scanned: number;
	    elapsedMs: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = source["root"];
	        this.keyword = source["keyword"];
	        this.recursive = source["recursive"];
	        this.items = this.convertValues(source["items"], FileEntry);
	        this.truncated = source["truncated"];
	        this.scanned = source["scanned"];
	        this.elapsedMs = source["elapsedMs"];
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
	export class Server {
	    authType: string;
	    privateKey?: string;
	    keyPassphrase?: string;
	    defaultRoot: boolean;
	    sudoPassword?: string;
	    keySet: boolean;
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    username: string;
	    password?: string;
	    groupIds: string[];
	    status: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Server(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.authType = source["authType"];
	        this.privateKey = source["privateKey"];
	        this.keyPassphrase = source["keyPassphrase"];
	        this.defaultRoot = source["defaultRoot"];
	        this.sudoPassword = source["sudoPassword"];
	        this.keySet = source["keySet"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.groupIds = source["groupIds"];
	        this.status = source["status"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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
	export class Settings {
	    maxConcurrent: number;
	    uploadTimeout: number;
	    commandTimeout: number;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.maxConcurrent = source["maxConcurrent"];
	        this.uploadTimeout = source["uploadTimeout"];
	        this.commandTimeout = source["commandTimeout"];
	        this.theme = source["theme"];
	    }
	}
	export class SystemService {
	    name: string;
	    description: string;
	    loadState: string;
	    activeState: string;
	    subState: string;
	    enabled: string;
	
	    static createFrom(source: any = {}) {
	        return new SystemService(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.loadState = source["loadState"];
	        this.activeState = source["activeState"];
	        this.subState = source["subState"];
	        this.enabled = source["enabled"];
	    }
	}
	export class TextFileContent {
	    path: string;
	    size: number;
	    base64: string;
	    encoding: string;
	    hasBOM: boolean;
	    eol: string;
	    eolMixed: boolean;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TextFileContent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.base64 = source["base64"];
	        this.encoding = source["encoding"];
	        this.hasBOM = source["hasBOM"];
	        this.eol = source["eol"];
	        this.eolMixed = source["eolMixed"];
	        this.truncated = source["truncated"];
	    }
	}
	export class TextFileMeta {
	    path: string;
	    name: string;
	    size: number;
	    encoding: string;
	    hasBOM: boolean;
	    binary: boolean;
	    eol: string;
	    eolMixed: boolean;
	    editable: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new TextFileMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.encoding = source["encoding"];
	        this.hasBOM = source["hasBOM"];
	        this.binary = source["binary"];
	        this.eol = source["eol"];
	        this.eolMixed = source["eolMixed"];
	        this.editable = source["editable"];
	        this.message = source["message"];
	    }
	}
	export class TextFileWriteRequest {
	    text: string;
	    encoding: string;
	    keepBOM: boolean;
	    eol: string;
	
	    static createFrom(source: any = {}) {
	        return new TextFileWriteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.encoding = source["encoding"];
	        this.keepBOM = source["keepBOM"];
	        this.eol = source["eol"];
	    }
	}

}

