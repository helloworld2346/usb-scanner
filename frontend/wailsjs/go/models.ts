export namespace config {
	
	export class ReportConfig {
	    Format: string;
	    OutputDir: string;
	
	    static createFrom(source: any = {}) {
	        return new ReportConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Format = source["Format"];
	        this.OutputDir = source["OutputDir"];
	    }
	}
	export class RulesConfig {
	    Dir: string;
	    MinScore: number;
	    Case: string;
	
	    static createFrom(source: any = {}) {
	        return new RulesConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Dir = source["Dir"];
	        this.MinScore = source["MinScore"];
	        this.Case = source["Case"];
	    }
	}
	export class DeepConfig {
	    TimeoutSec: number;
	    MaxPages: number;
	    MaxRenderMP: number;
	    MinTextLen: number;
	
	    static createFrom(source: any = {}) {
	        return new DeepConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.TimeoutSec = source["TimeoutSec"];
	        this.MaxPages = source["MaxPages"];
	        this.MaxRenderMP = source["MaxRenderMP"];
	        this.MinTextLen = source["MinTextLen"];
	    }
	}
	export class ScanConfig {
	    Mode: string;
	    Extensions: string[];
	    IncludeHidden: boolean;
	    IncludeTemp: boolean;
	    MaxFileSizeMB: number;
	    Workers: number;
	    Whitelist: string[];
	    SkipPaths: string[];
	    ScanScope: string;
	    HeaderBoost: number;
	
	    static createFrom(source: any = {}) {
	        return new ScanConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Mode = source["Mode"];
	        this.Extensions = source["Extensions"];
	        this.IncludeHidden = source["IncludeHidden"];
	        this.IncludeTemp = source["IncludeTemp"];
	        this.MaxFileSizeMB = source["MaxFileSizeMB"];
	        this.Workers = source["Workers"];
	        this.Whitelist = source["Whitelist"];
	        this.SkipPaths = source["SkipPaths"];
	        this.ScanScope = source["ScanScope"];
	        this.HeaderBoost = source["HeaderBoost"];
	    }
	}
	export class Config {
	    Scan: ScanConfig;
	    Deep: DeepConfig;
	    Rules: RulesConfig;
	    Report: ReportConfig;
	    ExeDir: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Scan = this.convertValues(source["Scan"], ScanConfig);
	        this.Deep = this.convertValues(source["Deep"], DeepConfig);
	        this.Rules = this.convertValues(source["Rules"], RulesConfig);
	        this.Report = this.convertValues(source["Report"], ReportConfig);
	        this.ExeDir = source["ExeDir"];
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

export namespace drive {
	
	export class Drive {
	    path: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new Drive(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.label = source["label"];
	    }
	}

}

export namespace rules {
	
	export class Rule {
	    id: string;
	    pattern: string;
	    is_regex: boolean;
	    type: string;
	    case_sensitive: boolean;
	    score: number;
	    case: string;
	    requires: string;
	    exclude?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Rule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.pattern = source["pattern"];
	        this.is_regex = source["is_regex"];
	        this.type = source["type"];
	        this.case_sensitive = source["case_sensitive"];
	        this.score = source["score"];
	        this.case = source["case"];
	        this.requires = source["requires"];
	        this.exclude = source["exclude"];
	    }
	}

}

