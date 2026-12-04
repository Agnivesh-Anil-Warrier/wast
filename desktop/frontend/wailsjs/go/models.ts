export namespace main {
	
	export class GenerationResult {
	    stickerPath: string;
	    audioPath: string;
	    stickerDataURL: string;
	    audioDataURL: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stickerPath = source["stickerPath"];
	        this.audioPath = source["audioPath"];
	        this.stickerDataURL = source["stickerDataURL"];
	        this.audioDataURL = source["audioDataURL"];
	    }
	}

}

