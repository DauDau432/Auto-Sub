export namespace config {
	
	export class CustomStyle {
	    id: string;
	    name: string;
	    desc: string;
	    prompt: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomStyle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.desc = source["desc"];
	        this.prompt = source["prompt"];
	    }
	}
	export class AppConfig {
	    llm_base_url: string;
	    llm_model: string;
	    llm_api_key: string;
	    translate_engine: string;
	    local_llm_model: string;
	    tts_engine: string;
	    tts_voice: string;
	    tts_rate: string;
	    whisper_model: string;
	    translation_style: string;
	    custom_styles: CustomStyle[];
	    tts_pitch: string;
	    tts_volume: string;
	    tts_max_speed: number;
	    tts_allow_overflow: boolean;
	    original_volume: number;
	    voice_volume: number;
	    ducking_enabled: boolean;
	    cache_enabled: boolean;
	    subtitle_mode: string;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.llm_base_url = source["llm_base_url"];
	        this.llm_model = source["llm_model"];
	        this.llm_api_key = source["llm_api_key"];
	        this.translate_engine = source["translate_engine"];
	        this.local_llm_model = source["local_llm_model"];
	        this.tts_engine = source["tts_engine"];
	        this.tts_voice = source["tts_voice"];
	        this.tts_rate = source["tts_rate"];
	        this.whisper_model = source["whisper_model"];
	        this.translation_style = source["translation_style"];
	        this.custom_styles = this.convertValues(source["custom_styles"], CustomStyle);
	        this.tts_pitch = source["tts_pitch"];
	        this.tts_volume = source["tts_volume"];
	        this.tts_max_speed = source["tts_max_speed"];
	        this.tts_allow_overflow = source["tts_allow_overflow"];
	        this.original_volume = source["original_volume"];
	        this.voice_volume = source["voice_volume"];
	        this.ducking_enabled = source["ducking_enabled"];
	        this.cache_enabled = source["cache_enabled"];
	        this.subtitle_mode = source["subtitle_mode"];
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

export namespace main {
	
	export class CheckResult {
	    name: string;
	    ok: boolean;
	    detail: string;
	    hint: string;
	    resource_id?: string;
	    size_mb?: number;
	
	    static createFrom(source: any = {}) {
	        return new CheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ok = source["ok"];
	        this.detail = source["detail"];
	        this.hint = source["hint"];
	        this.resource_id = source["resource_id"];
	        this.size_mb = source["size_mb"];
	    }
	}
	export class PipelineStatus {
	    step1_done: boolean;
	    step2_done: boolean;
	    step3_done: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PipelineStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.step1_done = source["step1_done"];
	        this.step2_done = source["step2_done"];
	        this.step3_done = source["step3_done"];
	    }
	}
	export class ResourceInfo {
	    id: string;
	    group: string;
	    name: string;
	    desc: string;
	    size_mb: number;
	    installed: boolean;
	    in_use: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ResourceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.group = source["group"];
	        this.name = source["name"];
	        this.desc = source["desc"];
	        this.size_mb = source["size_mb"];
	        this.installed = source["installed"];
	        this.in_use = source["in_use"];
	    }
	}

}

export namespace pipeline {
	
	export class LineState {
	    index: number;
	    text: string;
	    voice?: string;
	    cache_key?: string;
	    duration_ms?: number;
	    status?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new LineState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.text = source["text"];
	        this.voice = source["voice"];
	        this.cache_key = source["cache_key"];
	        this.duration_ms = source["duration_ms"];
	        this.status = source["status"];
	        this.error = source["error"];
	    }
	}
	export class ProjectState {
	    version: number;
	    video_path: string;
	    src_lang: string;
	    tgt_lang: string;
	    whisper_model: string;
	    whisper_done_at: string;
	    original_lines: number;
	    translation_style: string;
	    translate_done_at: string;
	    tts_engine: string;
	    tts_voice: string;
	    tts_rate: string;
	    tts_pitch: string;
	    tts_volume: string;
	    tts_done_at: string;
	    mix_done_at: string;
	    lines?: LineState[];
	
	    static createFrom(source: any = {}) {
	        return new ProjectState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.video_path = source["video_path"];
	        this.src_lang = source["src_lang"];
	        this.tgt_lang = source["tgt_lang"];
	        this.whisper_model = source["whisper_model"];
	        this.whisper_done_at = source["whisper_done_at"];
	        this.original_lines = source["original_lines"];
	        this.translation_style = source["translation_style"];
	        this.translate_done_at = source["translate_done_at"];
	        this.tts_engine = source["tts_engine"];
	        this.tts_voice = source["tts_voice"];
	        this.tts_rate = source["tts_rate"];
	        this.tts_pitch = source["tts_pitch"];
	        this.tts_volume = source["tts_volume"];
	        this.tts_done_at = source["tts_done_at"];
	        this.mix_done_at = source["mix_done_at"];
	        this.lines = this.convertValues(source["lines"], LineState);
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
	export class TranslationStyle {
	    id: string;
	    name: string;
	    desc: string;
	    prompt: string;
	    custom: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TranslationStyle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.desc = source["desc"];
	        this.prompt = source["prompt"];
	        this.custom = source["custom"];
	    }
	}
	export class Voice {
	    id: string;
	    name: string;
	    locale: string;
	    language: string;
	    gender: string;
	    desc: string;
	
	    static createFrom(source: any = {}) {
	        return new Voice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.locale = source["locale"];
	        this.language = source["language"];
	        this.gender = source["gender"];
	        this.desc = source["desc"];
	    }
	}

}

