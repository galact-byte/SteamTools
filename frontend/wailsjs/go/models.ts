export namespace models {
	
	export class AccountDTO {
	    id: string;
	    label: string;
	    steamId: string;
	    region: string;
	    hasWebKey: boolean;
	    isActive: boolean;
	    level: number;
	    gameCount: number;
	    cachedAt: string;
	    steamName: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.steamId = source["steamId"];
	        this.region = source["region"];
	        this.hasWebKey = source["hasWebKey"];
	        this.isActive = source["isActive"];
	        this.level = source["level"];
	        this.gameCount = source["gameCount"];
	        this.cachedAt = source["cachedAt"];
	        this.steamName = source["steamName"];
	    }
	}
	export class AccountExportItem {
	    label: string;
	    steamId: string;
	    region: string;
	    webKey?: string;
	    webKeyEnc?: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountExportItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.steamId = source["steamId"];
	        this.region = source["region"];
	        this.webKey = source["webKey"];
	        this.webKeyEnc = source["webKeyEnc"];
	    }
	}
	export class AccountInspectRow {
	    steamId: string;
	    label: string;
	    personaName: string;
	    playerLevel: number;
	    gameCount: number;
	    vacBanned: boolean;
	    numberOfVacBans: number;
	    numberOfGameBans: number;
	    timeCreated: string;
	    isPublic: boolean;
	    status: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountInspectRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.personaName = source["personaName"];
	        this.playerLevel = source["playerLevel"];
	        this.gameCount = source["gameCount"];
	        this.vacBanned = source["vacBanned"];
	        this.numberOfVacBans = source["numberOfVacBans"];
	        this.numberOfGameBans = source["numberOfGameBans"];
	        this.timeCreated = source["timeCreated"];
	        this.isPublic = source["isPublic"];
	        this.status = source["status"];
	        this.message = source["message"];
	    }
	}
	export class AccountInspectResult {
	    rows: AccountInspectRow[];
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new AccountInspectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = this.convertValues(source["rows"], AccountInspectRow);
	        this.messages = source["messages"];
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
	
	export class AccountsBackupCrypto {
	    alg: string;
	    kdf: string;
	    iter: number;
	    salt: string;

	    static createFrom(source: any = {}) {
	        return new AccountsBackupCrypto(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.alg = source["alg"];
	        this.kdf = source["kdf"];
	        this.iter = source["iter"];
	        this.salt = source["salt"];
	    }
	}

	export class AccountsExportDTO {
	    version: number;
	    exported: string;
	    crypto?: AccountsBackupCrypto;
	    accounts: AccountExportItem[];
	
	    static createFrom(source: any = {}) {
	        return new AccountsExportDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.exported = source["exported"];
	        this.crypto = this.convertValues(source["crypto"], AccountsBackupCrypto);
	        this.accounts = this.convertValues(source["accounts"], AccountExportItem);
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
	export class AccountsImportResult {
	    added: number;
	    updated: number;
	    skipped: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new AccountsImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.added = source["added"];
	        this.updated = source["updated"];
	        this.skipped = source["skipped"];
	        this.errors = source["errors"];
	    }
	}
	export class OverviewAccount {
	    accountId: string;
	    label: string;
	    personaName: string;
	    playerLevel: number;
	    gameCount: number;
	    totalPlaytime: number;
	    vacBanned: boolean;
	    isPublic: boolean;
	    status: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new OverviewAccount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountId = source["accountId"];
	        this.label = source["label"];
	        this.personaName = source["personaName"];
	        this.playerLevel = source["playerLevel"];
	        this.gameCount = source["gameCount"];
	        this.totalPlaytime = source["totalPlaytime"];
	        this.vacBanned = source["vacBanned"];
	        this.isPublic = source["isPublic"];
	        this.status = source["status"];
	        this.message = source["message"];
	    }
	}
	export class AccountsOverviewResult {
	    accounts: OverviewAccount[];
	    accountCount: number;
	    totalGames: number;
	    totalPlaytime: number;
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new AccountsOverviewResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], OverviewAccount);
	        this.accountCount = source["accountCount"];
	        this.totalGames = source["totalGames"];
	        this.totalPlaytime = source["totalPlaytime"];
	        this.messages = source["messages"];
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
	export class AccountsStateDTO {
	    accounts: AccountDTO[];
	    activeAccountId: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountsStateDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], AccountDTO);
	        this.activeAccountId = source["activeAccountId"];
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
	export class AchievementItem {
	    apiName: string;
	    displayName: string;
	    description: string;
	    icon: string;
	    iconGray: string;
	    hidden: boolean;
	    achieved: boolean;
	    unlockTime: string;
	    percent: number;
	    rare: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AchievementItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.apiName = source["apiName"];
	        this.displayName = source["displayName"];
	        this.description = source["description"];
	        this.icon = source["icon"];
	        this.iconGray = source["iconGray"];
	        this.hidden = source["hidden"];
	        this.achieved = source["achieved"];
	        this.unlockTime = source["unlockTime"];
	        this.percent = source["percent"];
	        this.rare = source["rare"];
	    }
	}
	export class AchievementAccountResult {
	    steamId: string;
	    label: string;
	    personaName: string;
	    unlockedCount: number;
	    totalCount: number;
	    status: string;
	    message: string;
	    missing: AchievementItem[];
	
	    static createFrom(source: any = {}) {
	        return new AchievementAccountResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.personaName = source["personaName"];
	        this.unlockedCount = source["unlockedCount"];
	        this.totalCount = source["totalCount"];
	        this.status = source["status"];
	        this.message = source["message"];
	        this.missing = this.convertValues(source["missing"], AchievementItem);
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
	export class AchievementCompareResult {
	    appId: number;
	    gameName: string;
	    accounts: AchievementAccountResult[];
	    validIds: string[];
	    commonUnlocked: AchievementItem[];
	    skipped: boolean;
	    skipReason: string;
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new AchievementCompareResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.gameName = source["gameName"];
	        this.accounts = this.convertValues(source["accounts"], AchievementAccountResult);
	        this.validIds = source["validIds"];
	        this.commonUnlocked = this.convertValues(source["commonUnlocked"], AchievementItem);
	        this.skipped = source["skipped"];
	        this.skipReason = source["skipReason"];
	        this.messages = source["messages"];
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
	
	export class AchievementsResult {
	    appId: number;
	    gameName: string;
	    achievements: AchievementItem[];
	    unlockedCount: number;
	    totalCount: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new AchievementsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.gameName = source["gameName"];
	        this.achievements = this.convertValues(source["achievements"], AchievementItem);
	        this.unlockedCount = source["unlockedCount"];
	        this.totalCount = source["totalCount"];
	        this.warning = source["warning"];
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
	export class AppDetailItem {
	    appId: number;
	    name: string;
	    headerImage: string;
	    price: string;
	    priceCents: number;
	    currency: string;
	    initialPrice: string;
	    initialCents: number;
	    discountPercent: number;
	    isDiscounted: boolean;
	    isFree: boolean;
	    priceFailed: boolean;
	    unsupported: boolean;
	    failReason: string;
	    failKind?: string;
	    cachedAt: string;
	    pending: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppDetailItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.headerImage = source["headerImage"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.currency = source["currency"];
	        this.initialPrice = source["initialPrice"];
	        this.initialCents = source["initialCents"];
	        this.discountPercent = source["discountPercent"];
	        this.isDiscounted = source["isDiscounted"];
	        this.isFree = source["isFree"];
	        this.priceFailed = source["priceFailed"];
	        this.unsupported = source["unsupported"];
	        this.failReason = source["failReason"];
	        this.failKind = source["failKind"];
	        this.cachedAt = source["cachedAt"];
	        this.pending = source["pending"];
	    }
	}
	export class AppDetailsResult {
	    items: AppDetailItem[];
	    count: number;
	    warning: string;
	    kind?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppDetailsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AppDetailItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
	        this.kind = source["kind"];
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
	export class AppGenreItem {
	    appId: number;
	    name: string;
	    genres: string[];
	    cachedAt: string;
	    failed: boolean;
	    failReason: string;
	    failKind?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppGenreItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.genres = source["genres"];
	        this.cachedAt = source["cachedAt"];
	        this.failed = source["failed"];
	        this.failReason = source["failReason"];
	        this.failKind = source["failKind"];
	    }
	}
	export class AppGenresResult {
	    items: AppGenreItem[];
	    count: number;
	    warning: string;
	    kind?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppGenresResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AppGenreItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
	        this.kind = source["kind"];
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
	export class AppReviewItem {
	    appId: number;
	    totalReviews: number;
	    totalPositive: number;
	    totalNegative: number;
	    positivePercent: string;
	    reviewScore: string;
	    reviewFailed: boolean;
	    failReason: string;
	    failKind?: string;
	    cachedAt: string;
	    pending: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppReviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.totalReviews = source["totalReviews"];
	        this.totalPositive = source["totalPositive"];
	        this.totalNegative = source["totalNegative"];
	        this.positivePercent = source["positivePercent"];
	        this.reviewScore = source["reviewScore"];
	        this.reviewFailed = source["reviewFailed"];
	        this.failReason = source["failReason"];
	        this.failKind = source["failKind"];
	        this.cachedAt = source["cachedAt"];
	        this.pending = source["pending"];
	    }
	}
	export class AppReviewsResult {
	    items: AppReviewItem[];
	    count: number;
	    warning: string;
	    kind?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppReviewsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AppReviewItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
	        this.kind = source["kind"];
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
	export class BadgeItem {
	    badgeId: number;
	    appId?: number;
	    level: number;
	    xp: number;
	    completionTime: string;
	    scarcity?: number;
	    borderColor?: number;
	    communityItemId?: string;
	
	    static createFrom(source: any = {}) {
	        return new BadgeItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.badgeId = source["badgeId"];
	        this.appId = source["appId"];
	        this.level = source["level"];
	        this.xp = source["xp"];
	        this.completionTime = source["completionTime"];
	        this.scarcity = source["scarcity"];
	        this.borderColor = source["borderColor"];
	        this.communityItemId = source["communityItemId"];
	    }
	}
	export class BadgesResult {
	    playerLevel: number;
	    playerXp: number;
	    playerXpNeededToLevelUp: number;
	    playerXpNeededCurrentLevel: number;
	    badges: BadgeItem[];
	    count: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new BadgesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.playerLevel = source["playerLevel"];
	        this.playerXp = source["playerXp"];
	        this.playerXpNeededToLevelUp = source["playerXpNeededToLevelUp"];
	        this.playerXpNeededCurrentLevel = source["playerXpNeededCurrentLevel"];
	        this.badges = this.convertValues(source["badges"], BadgeItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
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
	export class GameBanItem {
	    appId: number;
	    name: string;
	    banType: string;
	    banStart: string;
	
	    static createFrom(source: any = {}) {
	        return new GameBanItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.banType = source["banType"];
	        this.banStart = source["banStart"];
	    }
	}
	export class BanInfo {
	    steamId: string;
	    personaName: string;
	    communityBanned: boolean;
	    vacBanned: boolean;
	    numberOfVacBans: number;
	    daysSinceLastBan: number;
	    numberOfGameBans: number;
	    economyBan: string;
	    gameBans: GameBanItem[];
	    cachedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new BanInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.personaName = source["personaName"];
	        this.communityBanned = source["communityBanned"];
	        this.vacBanned = source["vacBanned"];
	        this.numberOfVacBans = source["numberOfVacBans"];
	        this.daysSinceLastBan = source["daysSinceLastBan"];
	        this.numberOfGameBans = source["numberOfGameBans"];
	        this.economyBan = source["economyBan"];
	        this.gameBans = this.convertValues(source["gameBans"], GameBanItem);
	        this.cachedAt = source["cachedAt"];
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
	export class BansResult {
	    ban: BanInfo;
	    warning: string;
	    fromCache: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BansResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ban = this.convertValues(source["ban"], BanInfo);
	        this.warning = source["warning"];
	        this.fromCache = source["fromCache"];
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
	export class CacheKindStats {
	    store: number;
	    wishlist: number;
	    review: number;
	    genre: number;
	    failClass: number;
	    query: number;
	    browse: number;
	    news: number;
	    charts: number;
	    humble: number;
	    hikari: number;
	    steamgal: number;
	    dlsite: number;
	    bannedgames: number;
	
	    static createFrom(source: any = {}) {
	        return new CacheKindStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.store = source["store"];
	        this.wishlist = source["wishlist"];
	        this.review = source["review"];
	        this.genre = source["genre"];
	        this.failClass = source["failClass"];
	        this.query = source["query"];
	        this.browse = source["browse"];
	        this.news = source["news"];
	        this.charts = source["charts"];
	        this.humble = source["humble"];
	        this.hikari = source["hikari"];
	        this.steamgal = source["steamgal"];
	        this.dlsite = source["dlsite"];
	        this.bannedgames = source["bannedgames"];
	    }
	}
	export class ClearCacheKinds {
	    store: boolean;
	    wishlist: boolean;
	    review: boolean;
	    genre: boolean;
	    failClass: boolean;
	    query: boolean;
	    browse: boolean;
	    news: boolean;
	    charts: boolean;
	    humble: boolean;
	    hikari: boolean;
	    steamgal: boolean;
	    dlsite: boolean;
	    bannedgames: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ClearCacheKinds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.store = source["store"];
	        this.wishlist = source["wishlist"];
	        this.review = source["review"];
	        this.genre = source["genre"];
	        this.failClass = source["failClass"];
	        this.query = source["query"];
	        this.browse = source["browse"];
	        this.news = source["news"];
	        this.charts = source["charts"];
	        this.humble = source["humble"];
	        this.hikari = source["hikari"];
	        this.steamgal = source["steamgal"];
	        this.dlsite = source["dlsite"];
	        this.bannedgames = source["bannedgames"];
	    }
	}
	export class CompareAccountCell {
	    steamId: string;
	    playtimeForever: number;
	    lastPlayed: string;
	    hasGame: boolean;
	    price: string;
	    priceCents: number;
	    currency: string;
	    isFree: boolean;
	    priceFailed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CompareAccountCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.playtimeForever = source["playtimeForever"];
	        this.lastPlayed = source["lastPlayed"];
	        this.hasGame = source["hasGame"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.currency = source["currency"];
	        this.isFree = source["isFree"];
	        this.priceFailed = source["priceFailed"];
	    }
	}
	export class CompareAccountStatus {
	    steamId: string;
	    label: string;
	    region: string;
	    status: string;
	    message: string;
	    gameCount: number;
	
	    static createFrom(source: any = {}) {
	        return new CompareAccountStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.region = source["region"];
	        this.status = source["status"];
	        this.message = source["message"];
	        this.gameCount = source["gameCount"];
	    }
	}
	export class CompareGameRow {
	    appId: number;
	    name: string;
	    cells: CompareAccountCell[];
	    highlight: boolean;
	    highlightSteamId: string;
	    highlightReason: string;
	
	    static createFrom(source: any = {}) {
	        return new CompareGameRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.cells = this.convertValues(source["cells"], CompareAccountCell);
	        this.highlight = source["highlight"];
	        this.highlightSteamId = source["highlightSteamId"];
	        this.highlightReason = source["highlightReason"];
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
	export class CompareExclusiveBlock {
	    steamId: string;
	    label: string;
	    games: CompareGameRow[];
	
	    static createFrom(source: any = {}) {
	        return new CompareExclusiveBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.games = this.convertValues(source["games"], CompareGameRow);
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
	
	export class EggSettings {
	    showLabNav: boolean;
	    labNav: Record<string, boolean>;
	    debugMode: boolean;
	    adultAck: boolean;
	    adultUnlock: boolean;
	    pinned: boolean;
	    found: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EggSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.showLabNav = source["showLabNav"];
	        this.labNav = source["labNav"];
	        this.debugMode = source["debugMode"];
	        this.adultAck = source["adultAck"];
	        this.adultUnlock = source["adultUnlock"];
	        this.pinned = source["pinned"];
	        this.found = source["found"];
	    }
	}
	export class ExchangeRatesDTO {
	    rates: Record<string, number>;
	    manual: Record<string, number>;
	    updatedAt: string;
	    source: string;
	    warning: string;
	    requested: string[];
	    failed: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExchangeRatesDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rates = source["rates"];
	        this.manual = source["manual"];
	        this.updatedAt = source["updatedAt"];
	        this.source = source["source"];
	        this.warning = source["warning"];
	        this.requested = source["requested"];
	        this.failed = source["failed"];
	    }
	}
	export class FriendCompareRow {
	    steamId: string;
	    personaName: string;
	    avatarFull: string;
	    inAccounts: string[];
	
	    static createFrom(source: any = {}) {
	        return new FriendCompareRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.personaName = source["personaName"];
	        this.avatarFull = source["avatarFull"];
	        this.inAccounts = source["inAccounts"];
	    }
	}
	export class FriendItem {
	    steamId: string;
	    personaName: string;
	    avatarFull: string;
	
	    static createFrom(source: any = {}) {
	        return new FriendItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.personaName = source["personaName"];
	        this.avatarFull = source["avatarFull"];
	    }
	}
	export class FriendsExclusiveBlock {
	    steamId: string;
	    label: string;
	    friends: FriendCompareRow[];
	
	    static createFrom(source: any = {}) {
	        return new FriendsExclusiveBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.friends = this.convertValues(source["friends"], FriendCompareRow);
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
	export class FriendsCompareResult {
	    accounts: CompareAccountStatus[];
	    validIds: string[];
	    common: FriendCompareRow[];
	    exclusive: FriendsExclusiveBlock[];
	    union: FriendCompareRow[];
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new FriendsCompareResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], CompareAccountStatus);
	        this.validIds = source["validIds"];
	        this.common = this.convertValues(source["common"], FriendCompareRow);
	        this.exclusive = this.convertValues(source["exclusive"], FriendsExclusiveBlock);
	        this.union = this.convertValues(source["union"], FriendCompareRow);
	        this.messages = source["messages"];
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
	
	export class FriendsResult {
	    friends: FriendItem[];
	    count: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new FriendsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.friends = this.convertValues(source["friends"], FriendItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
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
	
	export class StatItem {
	    name: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new StatItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	    }
	}
	export class GameStatsResult {
	    appId: number;
	    gameName: string;
	    stats: StatItem[];
	    count: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new GameStatsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.gameName = source["gameName"];
	        this.stats = this.convertValues(source["stats"], StatItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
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
	export class LibraryCompareResult {
	    accounts: CompareAccountStatus[];
	    validIds: string[];
	    intersection: CompareGameRow[];
	    exclusive: CompareExclusiveBlock[];
	    union: CompareGameRow[];
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new LibraryCompareResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], CompareAccountStatus);
	        this.validIds = source["validIds"];
	        this.intersection = this.convertValues(source["intersection"], CompareGameRow);
	        this.exclusive = this.convertValues(source["exclusive"], CompareExclusiveBlock);
	        this.union = this.convertValues(source["union"], CompareGameRow);
	        this.messages = source["messages"];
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
	export class NetworkSettingsDTO {
	    enabled: boolean;
	    mode: string;
	    proxyUrl: string;
	    proxyLabel: string;
	    timeoutSec: number;
	
	    static createFrom(source: any = {}) {
	        return new NetworkSettingsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.mode = source["mode"];
	        this.proxyUrl = source["proxyUrl"];
	        this.proxyLabel = source["proxyLabel"];
	        this.timeoutSec = source["timeoutSec"];
	    }
	}
	export class NewsItem {
	    title: string;
	    url: string;
	    author: string;
	    summary: string;
	    date: string;
	    feedName: string;
	
	    static createFrom(source: any = {}) {
	        return new NewsItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.url = source["url"];
	        this.author = source["author"];
	        this.summary = source["summary"];
	        this.date = source["date"];
	        this.feedName = source["feedName"];
	    }
	}
	export class NewsResult {
	    appId: number;
	    items: NewsItem[];
	    count: number;
	    warning: string;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NewsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.items = this.convertValues(source["items"], NewsItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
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
	
	export class OwnedGameItem {
	    appId: number;
	    name: string;
	    playtimeForever: number;
	    imgIconUrl: string;
	    lastPlayed: string;
	    rtimeLastPlayed: number;
	    parentAppId: number;
	    isFree: boolean;
	    price: string;
	    priceCents: number;
	    currency: string;
	    initialPrice: string;
	    initialCents: number;
	    discountPercent: number;
	    isDiscounted: boolean;
	    priceFailed: boolean;
	    unsupported: boolean;
	    storeFailReason: string;
	    storeCachedAt: string;
	    totalReviews: number;
	    totalPositive: number;
	    totalNegative: number;
	    positivePercent: string;
	    reviewFailed: boolean;
	    reviewFailReason: string;
	    reviewCachedAt: string;
	    region: string;
	
	    static createFrom(source: any = {}) {
	        return new OwnedGameItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.playtimeForever = source["playtimeForever"];
	        this.imgIconUrl = source["imgIconUrl"];
	        this.lastPlayed = source["lastPlayed"];
	        this.rtimeLastPlayed = source["rtimeLastPlayed"];
	        this.parentAppId = source["parentAppId"];
	        this.isFree = source["isFree"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.currency = source["currency"];
	        this.initialPrice = source["initialPrice"];
	        this.initialCents = source["initialCents"];
	        this.discountPercent = source["discountPercent"];
	        this.isDiscounted = source["isDiscounted"];
	        this.priceFailed = source["priceFailed"];
	        this.unsupported = source["unsupported"];
	        this.storeFailReason = source["storeFailReason"];
	        this.storeCachedAt = source["storeCachedAt"];
	        this.totalReviews = source["totalReviews"];
	        this.totalPositive = source["totalPositive"];
	        this.totalNegative = source["totalNegative"];
	        this.positivePercent = source["positivePercent"];
	        this.reviewFailed = source["reviewFailed"];
	        this.reviewFailReason = source["reviewFailReason"];
	        this.reviewCachedAt = source["reviewCachedAt"];
	        this.region = source["region"];
	    }
	}
	export class OwnedGamesResult {
	    games: OwnedGameItem[];
	    count: number;
	    warning: string;
	    region?: string;
	    exportedAt?: string;
	    includeStore?: boolean;
	    includeReviews?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OwnedGamesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.games = this.convertValues(source["games"], OwnedGameItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
	        this.region = source["region"];
	        this.exportedAt = source["exportedAt"];
	        this.includeStore = source["includeStore"];
	        this.includeReviews = source["includeReviews"];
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
	export class PlayerProfile {
	    steamId: string;
	    personaName: string;
	    avatarFull: string;
	    timeCreated: string;
	    onlineState: string;
	    isPublic: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlayerProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.personaName = source["personaName"];
	        this.avatarFull = source["avatarFull"];
	        this.timeCreated = source["timeCreated"];
	        this.onlineState = source["onlineState"];
	        this.isPublic = source["isPublic"];
	    }
	}
	export class PlayersOnlineResult {
	    appId: number;
	    playerCount: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new PlayersOnlineResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.playerCount = source["playerCount"];
	        this.warning = source["warning"];
	    }
	}
	export class PlaytimeAccountSummary {
	    steamId: string;
	    label: string;
	    personaName: string;
	    gameCount: number;
	    totalPlaytime: number;
	    status: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaytimeAccountSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.personaName = source["personaName"];
	        this.gameCount = source["gameCount"];
	        this.totalPlaytime = source["totalPlaytime"];
	        this.status = source["status"];
	        this.message = source["message"];
	    }
	}
	export class PlaytimeGameRow {
	    appId: number;
	    name: string;
	    totalPlaytime: number;
	    cells: CompareAccountCell[];
	
	    static createFrom(source: any = {}) {
	        return new PlaytimeGameRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.totalPlaytime = source["totalPlaytime"];
	        this.cells = this.convertValues(source["cells"], CompareAccountCell);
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
	export class PlaytimeStatsResult {
	    accounts: PlaytimeAccountSummary[];
	    validIds: string[];
	    totalPlaytimeAll: number;
	    topGames: PlaytimeGameRow[];
	    perGameComparison: PlaytimeGameRow[];
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new PlaytimeStatsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], PlaytimeAccountSummary);
	        this.validIds = source["validIds"];
	        this.totalPlaytimeAll = source["totalPlaytimeAll"];
	        this.topGames = this.convertValues(source["topGames"], PlaytimeGameRow);
	        this.perGameComparison = this.convertValues(source["perGameComparison"], PlaytimeGameRow);
	        this.messages = source["messages"];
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
	export class ProfileResult {
	    profile: PlayerProfile;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = this.convertValues(source["profile"], PlayerProfile);
	        this.warning = source["warning"];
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
	export class ProxyTestResult {
	    ok: boolean;
	    proxy: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.proxy = source["proxy"];
	        this.message = source["message"];
	    }
	}
	export class RecentGameItem {
	    appId: number;
	    name: string;
	    playtime2Weeks: number;
	    playtimeForever: number;
	    imgIconUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentGameItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.playtime2Weeks = source["playtime2Weeks"];
	        this.playtimeForever = source["playtimeForever"];
	        this.imgIconUrl = source["imgIconUrl"];
	    }
	}
	export class RecentGamesResult {
	    games: RecentGameItem[];
	    count: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentGamesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.games = this.convertValues(source["games"], RecentGameItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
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
	export class ResolveVanityResult {
	    steamId: string;
	    vanity: string;
	
	    static createFrom(source: any = {}) {
	        return new ResolveVanityResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.vanity = source["vanity"];
	    }
	}
	
	export class SteamChartItem {
	    rank: number;
	    appId: number;
	    name: string;
	    currentPlayers: number;
	    peakPlayers: number;
	    tags: string;
	    hasCurrent: boolean;
	    hasPeak: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SteamChartItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.currentPlayers = source["currentPlayers"];
	        this.peakPlayers = source["peakPlayers"];
	        this.tags = source["tags"];
	        this.hasCurrent = source["hasCurrent"];
	        this.hasPeak = source["hasPeak"];
	    }
	}
	export class SteamChartBoard {
	    id: string;
	    title: string;
	    items: SteamChartItem[];
	
	    static createFrom(source: any = {}) {
	        return new SteamChartBoard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.items = this.convertValues(source["items"], SteamChartItem);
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
	
	export class SteamChartsResult {
	    boards: SteamChartBoard[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new SteamChartsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.boards = this.convertValues(source["boards"], SteamChartBoard);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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
	export class SteamLevelResult {
	    steamId: string;
	    playerLevel: number;

	    static createFrom(source: any = {}) {
	        return new SteamLevelResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.playerLevel = source["playerLevel"];
	    }
	}
	export class StoreBrowseDetailResult {
	    appId: number;
	    name: string;
	    headerImage: string;
	    summary: string;
	    screenshots: string[];
	    dlc: number[];
	    price: string;
	    storeUrl: string;
	    warning: string;
	    fromCache: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseDetailResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.headerImage = source["headerImage"];
	        this.summary = source["summary"];
	        this.screenshots = source["screenshots"];
	        this.dlc = source["dlc"];
	        this.price = source["price"];
	        this.storeUrl = source["storeUrl"];
	        this.warning = source["warning"];
	        this.fromCache = source["fromCache"];
	    }
	}
	export class StoreBrowseItem {
	    appId: number;
	    name: string;
	    capsule: string;
	    price: string;
	    priceCents: number;
	    initialPrice: string;
	    initialCents: number;
	    discountPercent: number;
	    currency: string;
	    isFree: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.capsule = source["capsule"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.initialPrice = source["initialPrice"];
	        this.initialCents = source["initialCents"];
	        this.discountPercent = source["discountPercent"];
	        this.currency = source["currency"];
	        this.isFree = source["isFree"];
	    }
	}
	export class StoreBrowseFeaturedResult {
	    specials: StoreBrowseItem[];
	    topSellers: StoreBrowseItem[];
	    newReleases: StoreBrowseItem[];
	    comingSoon: StoreBrowseItem[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseFeaturedResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.specials = this.convertValues(source["specials"], StoreBrowseItem);
	        this.topSellers = this.convertValues(source["topSellers"], StoreBrowseItem);
	        this.newReleases = this.convertValues(source["newReleases"], StoreBrowseItem);
	        this.comingSoon = this.convertValues(source["comingSoon"], StoreBrowseItem);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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
	
	export class StoreBrowseQuery {
	    term: string;
	    cc: string;
	    lang: string;
	    start: number;
	    tagIds: string;
	    maxPrice: string;
	    specials: boolean;
	    hideFree: boolean;
	    category1: string;
	    filter: string;
	    adultOnly: boolean;
	    chineseOnly: boolean;
	    force: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.term = source["term"];
	        this.cc = source["cc"];
	        this.lang = source["lang"];
	        this.start = source["start"];
	        this.tagIds = source["tagIds"];
	        this.maxPrice = source["maxPrice"];
	        this.specials = source["specials"];
	        this.hideFree = source["hideFree"];
	        this.category1 = source["category1"];
	        this.filter = source["filter"];
	        this.adultOnly = source["adultOnly"];
	        this.chineseOnly = source["chineseOnly"];
	        this.force = source["force"];
	    }
	}
	export class StoreBrowseSearchResult {
	    items: StoreBrowseItem[];
	    total: number;
	    start: number;
	    count: number;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], StoreBrowseItem);
	        this.total = source["total"];
	        this.start = source["start"];
	        this.count = source["count"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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
	export class StoreBrowseTag {
	    id: number;
	    name: string;
	    nameEn: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseTag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.nameEn = source["nameEn"];
	    }
	}
	export class StoreBrowseTagListResult {
	    tags: StoreBrowseTag[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreBrowseTagListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tags = this.convertValues(source["tags"], StoreBrowseTag);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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
	export class TableExportDTO {
	    fileName: string;
	    headers: string[];
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new TableExportDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	    }
	}
	export class TableSheetDTO {
	    name: string;
	    headers: string[];
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new TableSheetDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	    }
	}
	export class TableSheetsDTO {
	    fileName: string;
	    sheets: TableSheetDTO[];
	
	    static createFrom(source: any = {}) {
	        return new TableSheetsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.sheets = this.convertValues(source["sheets"], TableSheetDTO);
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
	export class WishlistAccountCell {
	    steamId: string;
	    hasGame: boolean;
	    priority: number;
	    dateAdded: number;
	    price: string;
	    priceCents: number;
	    currency: string;
	    discountPercent: number;
	    isDiscounted: boolean;
	    isFree: boolean;
	    priceFailed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WishlistAccountCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.hasGame = source["hasGame"];
	        this.priority = source["priority"];
	        this.dateAdded = source["dateAdded"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.currency = source["currency"];
	        this.discountPercent = source["discountPercent"];
	        this.isDiscounted = source["isDiscounted"];
	        this.isFree = source["isFree"];
	        this.priceFailed = source["priceFailed"];
	    }
	}
	export class WishlistExclusiveBlock {
	    steamId: string;
	    label: string;
	    items: WishlistCompareRow[];
	
	    static createFrom(source: any = {}) {
	        return new WishlistExclusiveBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.label = source["label"];
	        this.items = this.convertValues(source["items"], WishlistCompareRow);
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
	export class WishlistCompareRow {
	    appId: number;
	    name: string;
	    price: string;
	    priceCents: number;
	    currency: string;
	    discountPercent: number;
	    isDiscounted: boolean;
	    isFree: boolean;
	    priceFailed: boolean;
	    unsupported: boolean;
	    failKind?: string;
	    failReason?: string;
	    cells: WishlistAccountCell[];
	
	    static createFrom(source: any = {}) {
	        return new WishlistCompareRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.currency = source["currency"];
	        this.discountPercent = source["discountPercent"];
	        this.isDiscounted = source["isDiscounted"];
	        this.isFree = source["isFree"];
	        this.priceFailed = source["priceFailed"];
	        this.unsupported = source["unsupported"];
	        this.failKind = source["failKind"];
	        this.failReason = source["failReason"];
	        this.cells = this.convertValues(source["cells"], WishlistAccountCell);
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
	export class WishlistCompareResult {
	    accounts: CompareAccountStatus[];
	    validIds: string[];
	    intersection: WishlistCompareRow[];
	    exclusive: WishlistExclusiveBlock[];
	    union: WishlistCompareRow[];
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new WishlistCompareResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], CompareAccountStatus);
	        this.validIds = source["validIds"];
	        this.intersection = this.convertValues(source["intersection"], WishlistCompareRow);
	        this.exclusive = this.convertValues(source["exclusive"], WishlistExclusiveBlock);
	        this.union = this.convertValues(source["union"], WishlistCompareRow);
	        this.messages = source["messages"];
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
	
	
	export class WishlistItem {
	    appId: number;
	    name: string;
	    priority: number;
	    dateAdded: number;
	    price: string;
	    priceCents: number;
	    currency: string;
	    discountPercent: number;
	    isDiscounted: boolean;
	    isFree: boolean;
	    priceFailed: boolean;
	    unsupported: boolean;
	    failReason?: string;
	    failKind?: string;
	
	    static createFrom(source: any = {}) {
	        return new WishlistItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.priority = source["priority"];
	        this.dateAdded = source["dateAdded"];
	        this.price = source["price"];
	        this.priceCents = source["priceCents"];
	        this.currency = source["currency"];
	        this.discountPercent = source["discountPercent"];
	        this.isDiscounted = source["isDiscounted"];
	        this.isFree = source["isFree"];
	        this.priceFailed = source["priceFailed"];
	        this.unsupported = source["unsupported"];
	        this.failReason = source["failReason"];
	        this.failKind = source["failKind"];
	    }
	}
	export class WishlistResult {
	    items: WishlistItem[];
	    count: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new WishlistResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], WishlistItem);
	        this.count = source["count"];
	        this.warning = source["warning"];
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


	export class SteamIDIdentity {
	    steamId64: string;
	    steamId: string;
	    steamId3: string;
	    profileUrl: string;
	    vanity?: string;

	    static createFrom(source: any = {}) {
	        return new SteamIDIdentity(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId64 = source["steamId64"];
	        this.steamId = source["steamId"];
	        this.steamId3 = source["steamId3"];
	        this.profileUrl = source["profileUrl"];
	        this.vanity = source["vanity"];
	    }
	}
	export class SteamAppSearchHit {
	    appId: number;
	    name: string;

	    static createFrom(source: any = {}) {
	        return new SteamAppSearchHit(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	    }
	}
	export class SteamAppSearchResult {
	    items: SteamAppSearchHit[];
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamAppSearchResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], SteamAppSearchHit);
	        this.warning = source["warning"];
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
	export class SteamAppLookup {
	    appId: number;
	    name: string;
	    type: string;
	    headerImage: string;
	    releaseDate: string;
	    developers: string[];
	    publishers: string[];
	    isFree: boolean;
	    price: string;
	    summary: string;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamAppLookup(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.headerImage = source["headerImage"];
	        this.releaseDate = source["releaseDate"];
	        this.developers = source["developers"];
	        this.publishers = source["publishers"];
	        this.isFree = source["isFree"];
	        this.price = source["price"];
	        this.summary = source["summary"];
	        this.warning = source["warning"];
	    }
	}
	export class BadgeCraftLevel {
	    level: number;
	    missingCards: number;
	    costCny: number;
	    xpGain: number;
	    alreadyDone: boolean;

	    static createFrom(source: any = {}) {
	        return new BadgeCraftLevel(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.missingCards = source["missingCards"];
	        this.costCny = source["costCny"];
	        this.xpGain = source["xpGain"];
	        this.alreadyDone = source["alreadyDone"];
	    }
	}
	export class BadgeCraftQuote {
	    steamId: string;
	    appId: number;
	    gameName: string;
	    ownedCards: number;
	    uniqueInSet: number;
	    currentBadge: number;
	    avgCardCny: number;
	    levels: BadgeCraftLevel[];
	    fullCostCny: number;
	    fullXp: number;
	    currentXp: number;
	    currentLevel: number;
	    estNewLevel: number;
	    inventoryOpen: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new BadgeCraftQuote(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.appId = source["appId"];
	        this.gameName = source["gameName"];
	        this.ownedCards = source["ownedCards"];
	        this.uniqueInSet = source["uniqueInSet"];
	        this.currentBadge = source["currentBadge"];
	        this.avgCardCny = source["avgCardCny"];
	        this.levels = this.convertValues(source["levels"], BadgeCraftLevel);
	        this.fullCostCny = source["fullCostCny"];
	        this.fullXp = source["fullXp"];
	        this.currentXp = source["currentXp"];
	        this.currentLevel = source["currentLevel"];
	        this.estNewLevel = source["estNewLevel"];
	        this.inventoryOpen = source["inventoryOpen"];
	        this.warning = source["warning"];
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
	export class InventoryCardGame {
	    appId: number;
	    name: string;

	    static createFrom(source: any = {}) {
	        return new InventoryCardGame(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	    }
	}
	export class InventoryCardGamesResult {
	    steamId: string;
	    games: InventoryCardGame[];
	    inventoryOpen: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new InventoryCardGamesResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.games = this.convertValues(source["games"], InventoryCardGame);
	        this.inventoryOpen = source["inventoryOpen"];
	        this.warning = source["warning"];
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
	export class CardFarmGame {
	    appId: number;
	    name: string;
	    remaining: number;

	    static createFrom(source: any = {}) {
	        return new CardFarmGame(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.remaining = source["remaining"];
	    }
	}
	export class CardFarmingStatus {
	    steamId: string;
	    remainingGames: CardFarmGame[];
	    finishedGames: CardFarmGame[];
	    remainingCards: number;
	    estMinutes: number;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new CardFarmingStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.remainingGames = this.convertValues(source["remainingGames"], CardFarmGame);
	        this.finishedGames = this.convertValues(source["finishedGames"], CardFarmGame);
	        this.remainingCards = source["remainingCards"];
	        this.estMinutes = source["estMinutes"];
	        this.warning = source["warning"];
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


	export class BannedGameDetailResult {
	    id: string;
	    appId: number;
	    name: string;
	    developer: string;
	    publisher: string;
	    status: string;
	    date: string;
	    notes?: string;
	    altNames?: string[];
	    headerImage?: string;
	    capsuleImage?: string;
	    libraryImage?: string;
	    logoImage?: string;
	    pageBgImage?: string;
	    heroCapsuleImage?: string;
	    libraryHeroImage?: string;
	    screenshots?: string[];
	    videos?: string[];
	    links?: string[];
	    steamUrl?: string;
	    sourceUrl?: string;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new BannedGameDetailResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.developer = source["developer"];
	        this.publisher = source["publisher"];
	        this.status = source["status"];
	        this.date = source["date"];
	        this.notes = source["notes"];
	        this.altNames = source["altNames"];
	        this.headerImage = source["headerImage"];
	        this.capsuleImage = source["capsuleImage"];
	        this.libraryImage = source["libraryImage"];
	        this.logoImage = source["logoImage"];
	        this.pageBgImage = source["pageBgImage"];
	        this.heroCapsuleImage = source["heroCapsuleImage"];
	        this.libraryHeroImage = source["libraryHeroImage"];
	        this.screenshots = source["screenshots"];
	        this.videos = source["videos"];
	        this.links = source["links"];
	        this.steamUrl = source["steamUrl"];
	        this.sourceUrl = source["sourceUrl"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
	    }
	}

	export class BannedGameItem {
	    id: string;
	    appId: number;
	    name: string;
	    developer: string;
	    publisher: string;
	    status: string;
	    date: string;
	    notes?: string;
	    altNames?: string[];
	    headerImage?: string;
	    capsuleImage?: string;
	    libraryImage?: string;
	    logoImage?: string;
	    pageBgImage?: string;
	    heroCapsuleImage?: string;
	    libraryHeroImage?: string;
	    screenshots?: string[];
	    videos?: string[];
	    links?: string[];
	    steamUrl?: string;
	    sourceUrl?: string;

	    static createFrom(source: any = {}) {
	        return new BannedGameItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.developer = source["developer"];
	        this.publisher = source["publisher"];
	        this.status = source["status"];
	        this.date = source["date"];
	        this.notes = source["notes"];
	        this.altNames = source["altNames"];
	        this.headerImage = source["headerImage"];
	        this.capsuleImage = source["capsuleImage"];
	        this.libraryImage = source["libraryImage"];
	        this.logoImage = source["logoImage"];
	        this.pageBgImage = source["pageBgImage"];
	        this.heroCapsuleImage = source["heroCapsuleImage"];
	        this.libraryHeroImage = source["libraryHeroImage"];
	        this.screenshots = source["screenshots"];
	        this.videos = source["videos"];
	        this.links = source["links"];
	        this.steamUrl = source["steamUrl"];
	        this.sourceUrl = source["sourceUrl"];
	    }
	}

	export class BannedGamesResult {
	    items: BannedGameItem[];
	    total: number;
	    removed: number;
	    unreleased: number;
	    unpublished: number;
	    delisted: number;
	    available: number;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new BannedGamesResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], BannedGameItem);
	        this.total = source["total"];
	        this.removed = source["removed"];
	        this.unreleased = source["unreleased"];
	        this.unpublished = source["unpublished"];
	        this.delisted = source["delisted"];
	        this.available = source["available"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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

	export class DlsiteItem {
	    workNo: string;
	    name: string;
	    url: string;
	    image: string;
	    maker: string;
	    makerId: string;
	    price: string;
	    original: string;
	    discount: string;
	    rating: string;
	    dlCount: string;
	    release: string;
	    workType: string;
	    age: string;
	    rank: number;
	    onSale: boolean;
	    site: string;

	    static createFrom(source: any = {}) {
	        return new DlsiteItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workNo = source["workNo"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.maker = source["maker"];
	        this.makerId = source["makerId"];
	        this.price = source["price"];
	        this.original = source["original"];
	        this.discount = source["discount"];
	        this.rating = source["rating"];
	        this.dlCount = source["dlCount"];
	        this.release = source["release"];
	        this.workType = source["workType"];
	        this.age = source["age"];
	        this.rank = source["rank"];
	        this.onSale = source["onSale"];
	        this.site = source["site"];
	    }
	}

	export class DlsiteListQuery {
	    kind: string;
	    site: string;
	    term: string;
	    order: string;
	    page: number;

	    static createFrom(source: any = {}) {
	        return new DlsiteListQuery(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.site = source["site"];
	        this.term = source["term"];
	        this.order = source["order"];
	        this.page = source["page"];
	    }
	}

	export class DlsiteListResult {
	    kind: string;
	    site: string;
	    term: string;
	    order: string;
	    page: number;
	    pages: number;
	    items: DlsiteItem[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new DlsiteListResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.site = source["site"];
	        this.term = source["term"];
	        this.order = source["order"];
	        this.page = source["page"];
	        this.pages = source["pages"];
	        this.items = this.convertValues(source["items"], DlsiteItem);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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

	export class DlsiteProductResult {
	    workNo: string;
	    name: string;
	    url: string;
	    image: string;
	    samples: string[];
	    maker: string;
	    makerId: string;
	    price: string;
	    original: string;
	    discount: string;
	    rating: string;
	    rateCount: string;
	    dlCount: string;
	    release: string;
	    workType: string;
	    age: string;
	    site: string;
	    intro: string;
	    genres: string[];
	    voiceBy: string[];
	    illustBy: string[];
	    scenarioBy: string[];
	    onSale: boolean;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new DlsiteProductResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workNo = source["workNo"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.samples = source["samples"];
	        this.maker = source["maker"];
	        this.makerId = source["makerId"];
	        this.price = source["price"];
	        this.original = source["original"];
	        this.discount = source["discount"];
	        this.rating = source["rating"];
	        this.rateCount = source["rateCount"];
	        this.dlCount = source["dlCount"];
	        this.release = source["release"];
	        this.workType = source["workType"];
	        this.age = source["age"];
	        this.site = source["site"];
	        this.intro = source["intro"];
	        this.genres = source["genres"];
	        this.voiceBy = source["voiceBy"];
	        this.illustBy = source["illustBy"];
	        this.scenarioBy = source["scenarioBy"];
	        this.onSale = source["onSale"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
	    }
	}

	export class HikariShopDetailResult {
	    slug: string;
	    name: string;
	    url: string;
	    image: string;
	    status: string;
	    price: string;
	    genre: string;
	    maker: string;
	    publisher: string;
	    release: string;
	    intro: string;
	    officialUrl: string;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new HikariShopDetailResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slug = source["slug"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.status = source["status"];
	        this.price = source["price"];
	        this.genre = source["genre"];
	        this.maker = source["maker"];
	        this.publisher = source["publisher"];
	        this.release = source["release"];
	        this.intro = source["intro"];
	        this.officialUrl = source["officialUrl"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
	    }
	}

	export class HikariShopItem {
	    slug: string;
	    name: string;
	    url: string;
	    image: string;
	    status: string;
	    price: string;
	    brand: string;

	    static createFrom(source: any = {}) {
	        return new HikariShopItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slug = source["slug"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.status = source["status"];
	        this.price = source["price"];
	        this.brand = source["brand"];
	    }
	}

	export class HikariShopListResult {
	    items: HikariShopItem[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new HikariShopListResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], HikariShopItem);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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

	export class HumbleBundleGame {
	    name: string;
	    machineName: string;

	    static createFrom(source: any = {}) {
	        return new HumbleBundleGame(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.machineName = source["machineName"];
	    }
	}

	export class HumbleBundleTier {
	    id: string;
	    header: string;
	    price: string;
	    currency: string;
	    items: HumbleBundleGame[];

	    static createFrom(source: any = {}) {
	        return new HumbleBundleTier(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.header = source["header"];
	        this.price = source["price"];
	        this.currency = source["currency"];
	        this.items = this.convertValues(source["items"], HumbleBundleGame);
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

	export class HumbleBundleDetailResult {
	    machineName: string;
	    name: string;
	    url: string;
	    path: string;
	    endAt: string;
	    msrp: string;
	    minPrice: string;
	    tiers: HumbleBundleTier[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new HumbleBundleDetailResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.machineName = source["machineName"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.path = source["path"];
	        this.endAt = source["endAt"];
	        this.msrp = source["msrp"];
	        this.minPrice = source["minPrice"];
	        this.tiers = this.convertValues(source["tiers"], HumbleBundleTier);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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

	export class HumbleBundleItem {
	    machineName: string;
	    name: string;
	    url: string;
	    path: string;
	    image: string;
	    blurb: string;
	    highlights: string[];
	    startAt: string;
	    endAt: string;
	    sold: number;

	    static createFrom(source: any = {}) {
	        return new HumbleBundleItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.machineName = source["machineName"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.path = source["path"];
	        this.image = source["image"];
	        this.blurb = source["blurb"];
	        this.highlights = source["highlights"];
	        this.startAt = source["startAt"];
	        this.endAt = source["endAt"];
	        this.sold = source["sold"];
	    }
	}

	export class HumbleBundleListResult {
	    items: HumbleBundleItem[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new HumbleBundleListResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], HumbleBundleItem);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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

	export class ImportLocalAccountRequest {
	    steamId: string;
	    region: string;

	    static createFrom(source: any = {}) {
	        return new ImportLocalAccountRequest(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.region = source["region"];
	    }
	}

	export class ImportLocalAccountsResult {
	    imported: number;
	    skipped: number;
	    failed?: string[];

	    static createFrom(source: any = {}) {
	        return new ImportLocalAccountsResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imported = source["imported"];
	        this.skipped = source["skipped"];
	        this.failed = source["failed"];
	    }
	}

	export class LocalSteamAccountDTO {
	    steamId: string;
	    accountName: string;
	    personaName: string;
	    lastLogin: string;
	    alreadyAdded: boolean;

	    static createFrom(source: any = {}) {
	        return new LocalSteamAccountDTO(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamId = source["steamId"];
	        this.accountName = source["accountName"];
	        this.personaName = source["personaName"];
	        this.lastLogin = source["lastLogin"];
	        this.alreadyAdded = source["alreadyAdded"];
	    }
	}

	export class LocalSteamAccountsResult {
	    available: boolean;
	    message: string;
	    accounts: LocalSteamAccountDTO[];

	    static createFrom(source: any = {}) {
	        return new LocalSteamAccountsResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.accounts = this.convertValues(source["accounts"], LocalSteamAccountDTO);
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

	export class SmisPlatQuote {
	    platform: string;
	    sellPrice: number;
	    buyPrice: number;
	    toSteamSell: number;
	    toSteamBuy: number;
	    steamToSell: number;
	    steamToBuy: number;
	    url: string;

	    static createFrom(source: any = {}) {
	        return new SmisPlatQuote(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.sellPrice = source["sellPrice"];
	        this.buyPrice = source["buyPrice"];
	        this.toSteamSell = source["toSteamSell"];
	        this.toSteamBuy = source["toSteamBuy"];
	        this.steamToSell = source["steamToSell"];
	        this.steamToBuy = source["steamToBuy"];
	        this.url = source["url"];
	    }
	}

	export class SmisExchangeItem {
	    id: number;
	    appId: number;
	    name: string;
	    hashName: string;
	    cover: string;
	    platform: string;
	    ratio: number;
	    steamPrice: number;
	    platPrice: number;
	    netPrice: number;
	    weekChange: number;
	    steamQty: number;
	    updated: string;
	    steamUrl: string;
	    platUrl: string;
	    quotes: SmisPlatQuote[];

	    static createFrom(source: any = {}) {
	        return new SmisExchangeItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.hashName = source["hashName"];
	        this.cover = source["cover"];
	        this.platform = source["platform"];
	        this.ratio = source["ratio"];
	        this.steamPrice = source["steamPrice"];
	        this.platPrice = source["platPrice"];
	        this.netPrice = source["netPrice"];
	        this.weekChange = source["weekChange"];
	        this.steamQty = source["steamQty"];
	        this.updated = source["updated"];
	        this.steamUrl = source["steamUrl"];
	        this.platUrl = source["platUrl"];
	        this.quotes = this.convertValues(source["quotes"], SmisPlatQuote);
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

	export class SmisExchangeDetail {
	    item: SmisExchangeItem;
	    steamSell: number;
	    steamBuy: number;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SmisExchangeDetail(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.item = this.convertValues(source["item"], SmisExchangeItem);
	        this.steamSell = source["steamSell"];
	        this.steamBuy = source["steamBuy"];
	        this.warning = source["warning"];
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

	export class SmisExchangeQuery {
	    page: number;
	    appId: string;
	    model: number;
	    platforms: string[];
	    minPrice: number;
	    maxPrice: number;
	    minQty: number;
	    minRate: number;
	    maxRate: number;
	    minutes: number;

	    static createFrom(source: any = {}) {
	        return new SmisExchangeQuery(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.appId = source["appId"];
	        this.model = source["model"];
	        this.platforms = source["platforms"];
	        this.minPrice = source["minPrice"];
	        this.maxPrice = source["maxPrice"];
	        this.minQty = source["minQty"];
	        this.minRate = source["minRate"];
	        this.maxRate = source["maxRate"];
	        this.minutes = source["minutes"];
	    }
	}

	export class SmisExchangeResult {
	    items: SmisExchangeItem[];
	    page: number;
	    pageSize: number;
	    lastPage: boolean;
	    appId: string;
	    model: number;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SmisExchangeResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], SmisExchangeItem);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.lastPage = source["lastPage"];
	        this.appId = source["appId"];
	        this.model = source["model"];
	        this.warning = source["warning"];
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

	export class SteamGalDetailResult {
	    slug: string;
	    name: string;
	    url: string;
	    image: string;
	    appId: number;
	    steamUrl: string;
	    price: string;
	    lowest: string;
	    alias: string;
	    review: string;
	    maker: string;
	    intro: string;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamGalDetailResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slug = source["slug"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.appId = source["appId"];
	        this.steamUrl = source["steamUrl"];
	        this.price = source["price"];
	        this.lowest = source["lowest"];
	        this.alias = source["alias"];
	        this.review = source["review"];
	        this.maker = source["maker"];
	        this.intro = source["intro"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
	    }
	}

	export class SteamGalItem {
	    slug: string;
	    name: string;
	    url: string;
	    image: string;
	    blurb: string;
	    maker: string;
	    review: string;
	    price: string;
	    original: string;
	    discount: string;
	    appId: number;

	    static createFrom(source: any = {}) {
	        return new SteamGalItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slug = source["slug"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.blurb = source["blurb"];
	        this.maker = source["maker"];
	        this.review = source["review"];
	        this.price = source["price"];
	        this.original = source["original"];
	        this.discount = source["discount"];
	        this.appId = source["appId"];
	    }
	}

	export class SteamGalListResult {
	    kind: string;
	    page: number;
	    pages: number;
	    items: SteamGalItem[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamGalListResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.page = source["page"];
	        this.pages = source["pages"];
	        this.items = this.convertValues(source["items"], SteamGalItem);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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

	export class SteamPySaleItem {
	    saleId: string;
	    keyPrice: number;
	    discount: number;
	    stock: number;
	    sold: number;
	    steamName: string;

	    static createFrom(source: any = {}) {
	        return new SteamPySaleItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saleId = source["saleId"];
	        this.keyPrice = source["keyPrice"];
	        this.discount = source["discount"];
	        this.stock = source["stock"];
	        this.sold = source["sold"];
	        this.steamName = source["steamName"];
	    }
	}

	export class SteamPyGameItem {
	    gameId: string;
	    appId: number;
	    name: string;
	    nameEn: string;
	    cover: string;
	    oriPrice: number;
	    gamePrice: number;
	    hisPrice: number;
	    keyPrice: number;
	    keySales: number;
	    keyDiscount: number;
	    steamUrl: string;
	    type: string;
	    languages: string;

	    static createFrom(source: any = {}) {
	        return new SteamPyGameItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gameId = source["gameId"];
	        this.appId = source["appId"];
	        this.name = source["name"];
	        this.nameEn = source["nameEn"];
	        this.cover = source["cover"];
	        this.oriPrice = source["oriPrice"];
	        this.gamePrice = source["gamePrice"];
	        this.hisPrice = source["hisPrice"];
	        this.keyPrice = source["keyPrice"];
	        this.keySales = source["keySales"];
	        this.keyDiscount = source["keyDiscount"];
	        this.steamUrl = source["steamUrl"];
	        this.type = source["type"];
	        this.languages = source["languages"];
	    }
	}

	export class SteamPyDetailResult {
	    game: SteamPyGameItem;
	    sales: SteamPySaleItem[];
	    saleTotal: number;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamPyDetailResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.game = this.convertValues(source["game"], SteamPyGameItem);
	        this.sales = this.convertValues(source["sales"], SteamPySaleItem);
	        this.saleTotal = source["saleTotal"];
	        this.warning = source["warning"];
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

	export class SteamPyListResult {
	    items: SteamPyGameItem[];
	    page: number;
	    totalPages: number;
	    totalElements: number;
	    query: string;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamPyListResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], SteamPyGameItem);
	        this.page = source["page"];
	        this.totalPages = source["totalPages"];
	        this.totalElements = source["totalElements"];
	        this.query = source["query"];
	        this.warning = source["warning"];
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

	export class SteamPyMatchResult {
	    appId: number;
	    found: boolean;
	    game: SteamPyGameItem;
	    warning: string;

	    static createFrom(source: any = {}) {
	        return new SteamPyMatchResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appId = source["appId"];
	        this.found = source["found"];
	        this.game = this.convertValues(source["game"], SteamPyGameItem);
	        this.warning = source["warning"];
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

	export class SteamPyStatusDTO {
	    hasToken: boolean;

	    static createFrom(source: any = {}) {
	        return new SteamPyStatusDTO(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasToken = source["hasToken"];
	    }
	}

	export class SteamPyTestResult {
	    ok: boolean;
	    message: string;

	    static createFrom(source: any = {}) {
	        return new SteamPyTestResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	    }
	}
}

export namespace settings {

	export class WallpaperSettings {
	    enabled: boolean;
	    file?: string;
	    stamp?: number;
	    mask: number;
	    blur: number;
	    panel: number;
	    fillMode: string;

	    static createFrom(source: any = {}) {
	        return new WallpaperSettings(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.file = source["file"];
	        this.stamp = source["stamp"];
	        this.mask = source["mask"];
	        this.blur = source["blur"];
	        this.panel = source["panel"];
	        this.fillMode = source["fillMode"];
	    }
	}

}

export namespace wallhaven {

	export class Item {
	    id: string;
	    url: string;
	    imageURL: string;
	    thumbURL: string;
	    fileType: string;
	    width: number;
	    height: number;
	    fileSize: number;

	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.url = source["url"];
	        this.imageURL = source["imageURL"];
	        this.thumbURL = source["thumbURL"];
	        this.fileType = source["fileType"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.fileSize = source["fileSize"];
	    }
	}
	export class SearchOptions {
	    query: string;
	    category: string;
	    page: number;

	    static createFrom(source: any = {}) {
	        return new SearchOptions(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.category = source["category"];
	        this.page = source["page"];
	    }
	}
	export class SearchResult {
	    items: Item[];
	    page: number;
	    lastPage: number;
	    total: number;

	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Item);
	        this.page = source["page"];
	        this.lastPage = source["lastPage"];
	        this.total = source["total"];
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
