export namespace main {
	
	export class GenerateRequest {
	    count: number;
	    version: string;
	    format: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.version = source["version"];
	        this.format = source["format"];
	    }
	}
	export class GenerateResult {
	    success: boolean;
	    message: string;
	    filePath: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new GenerateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.filePath = source["filePath"];
	        this.count = source["count"];
	    }
	}

}

