import{M as nr,_ as xe}from"./index-vJWfk8bp.js";function or(t,e){return function(){return t.apply(e,arguments)}}const{toString:Jr}=Object.prototype,{getPrototypeOf:Q}=Object,{iterator:Ot,toStringTag:ir}=Symbol,Z=(({hasOwnProperty:t})=>(e,r)=>t.call(e,r))(Object.prototype),pr=t=>typeof t=="string"&&(t==="__proto__"||t==="constructor"||t==="prototype"),Wt=(t,e,r)=>t===Object.prototype||!r&&e===null,Xr=t=>{if(!Object.isExtensible(t))return!1;const e=Object.getOwnPropertyNames(t);return Object.getOwnPropertySymbols&&e.push(...Object.getOwnPropertySymbols(t)),e.every(r=>{if(pr(r))return!1;const a=Object.getOwnPropertyDescriptor(t,r);return!!a&&a.configurable&&a.writable===!0})},ge=(t,e)=>{let r=t;const a=[];for(;r!=null;){if(a.indexOf(r)!==-1)return!1;a.push(r);const s=Q(r);if(Wt(r,s,r===t))return!1;if(Z(r,e))return!0;r=s}return!1},Gr=(t,e)=>t!=null&&ge(t,e)?t[e]:void 0,Qr=t=>{if(t==null||typeof t!="object"&&typeof t!="function")return t;const e=Q(t);if(e===null&&Xr(t))return t;const r=Object.create(null),a=Object.create(null),s=[];let o=t;for(;o!=null&&s.indexOf(o)===-1;){s.push(o);const n=o===t?e:Q(o);if(Wt(o,n,o===t))break;const p=Object.getOwnPropertyNames(o);Object.getOwnPropertySymbols&&p.push(...Object.getOwnPropertySymbols(o));for(const i of p)pr(i)||Z(a,i)||(r[i]=t[i],a[i]=!0);o=n}return r},he=(t=>e=>{const r=Jr.call(e);return t[r]||(t[r]=r.slice(8,-1).toLowerCase())})(Object.create(null)),$=t=>(t=t.toLowerCase(),e=>he(e)===t),Ht=t=>e=>typeof e===t,{isArray:lt}=Array,ut=Ht("undefined");function ht(t){return t!==null&&!ut(t)&&t.constructor!==null&&!ut(t.constructor)&&F(t.constructor.isBuffer)&&t.constructor.isBuffer(t)}const lr=$("ArrayBuffer");function Zr(t){let e;return typeof ArrayBuffer<"u"&&ArrayBuffer.isView?e=ArrayBuffer.isView(t):e=t&&t.buffer&&lr(t.buffer),e}const Yr=Ht("string"),F=Ht("function"),ta=Ht("number"),bt=t=>t!==null&&typeof t=="object",ea=t=>t===!0||t===!1,Nt=t=>{if(!bt(t))return!1;const e=Q(t);return(e===null||e===Object.prototype||Q(e)===null)&&(Wt(t,e,!0)||!Z(t,ir)&&!Z(t,Ot))},ra=t=>{if(!bt(t)||ht(t))return!1;try{return Object.keys(t).length===0&&Object.getPrototypeOf(t)===Object.prototype}catch{return!1}},aa=$("Date"),sa=$("File"),na=t=>!!(t&&typeof t.uri<"u"),oa=t=>t&&typeof t.getParts<"u",ia=$("Blob"),pa=$("FileList"),la=$("Set"),ua=t=>bt(t)&&F(t.pipe);function ma(){return typeof globalThis<"u"?globalThis:typeof self<"u"?self:typeof window<"u"?window:typeof global<"u"?global:{}}const ke=ma(),Ae=typeof ke.FormData<"u"?ke.FormData:void 0,ca=t=>{if(!t)return!1;if(Ae&&t instanceof Ae)return!0;const e=Q(t);if(!e||e===Object.prototype||!F(t.append))return!1;const r=he(t);return r==="formdata"||r==="object"&&F(t.toString)&&t.toString()==="[object FormData]"},da=$("URLSearchParams"),[fa,ga,ha,ba]=["ReadableStream","Request","Response","Headers"].map($),wa=t=>t.trim?t.trim():t.replace(/^[\s\uFEFF\xA0]+|[\s\uFEFF\xA0]+$/g,"");function Bt(t,e,{allOwnKeys:r=!1}={}){if(t===null||typeof t>"u")return;let a,s;if(typeof t!="object"&&(t=[t]),lt(t))for(a=0,s=t.length;a<s;a++)e.call(null,t[a],a,t);else{if(ht(t))return;const o=r?Object.getOwnPropertyNames(t):Object.keys(t),n=o.length;let p;for(a=0;a<n;a++)p=o[a],e.call(null,t[p],p,t)}}function ya(t,e){if(ht(t))return null;e=e.toLowerCase();const r=Object.keys(t);let a=r.length,s;for(;a-- >0;)if(s=r[a],e===s.toLowerCase())return s;return null}const it=typeof globalThis<"u"?globalThis:typeof self<"u"?self:typeof window<"u"?window:global,ur=t=>!ut(t)&&t!==it;function le(...t){const{caseless:e,skipUndefined:r}=ur(this)&&this||{},a={},s=e?Object.create(null):null,o=(n,p)=>{if(p==="__proto__"||p==="constructor"||p==="prototype")return;let i=p;if(s&&typeof p=="string"){const c=p.toLowerCase(),u=s[c];u!==void 0&&Z(a,u)?i=u:s[c]=p}const m=Z(a,i)?a[i]:void 0;Nt(m)&&Nt(n)?a[i]=le(m,n):Nt(n)?a[i]=le({},n):lt(n)?a[i]=n.slice():(!r||!ut(n))&&(a[i]=n)};for(let n=0,p=t.length;n<p;n++){const i=t[n];if(!i||ht(i)||(Bt(i,o),typeof i!="object"||lt(i)||!Object.getOwnPropertySymbols))continue;const m=Object.getOwnPropertySymbols(i);for(let c=0;c<m.length;c++){const u=m[c];Ba.call(i,u)&&o(i[u],u)}}return a}const Ea=(t,e,r,{allOwnKeys:a}={})=>(Bt(e,(s,o)=>{r&&F(s)?Object.defineProperty(t,o,{__proto__:null,value:or(s,r),writable:!0,enumerable:!0,configurable:!0}):Object.defineProperty(t,o,{__proto__:null,value:s,writable:!0,enumerable:!0,configurable:!0})},{allOwnKeys:a}),t),Pa=t=>(t.charCodeAt(0)===65279&&(t=t.slice(1)),t),Ra=(t,e,r,a)=>{t.prototype=Object.create(e.prototype,a),Object.defineProperty(t.prototype,"constructor",{__proto__:null,value:t,writable:!0,enumerable:!1,configurable:!0}),Object.defineProperty(t,"super",{__proto__:null,value:e.prototype}),r&&Object.assign(t.prototype,r)},_a=(t,e,r,a)=>{let s,o,n;const p={};if(e=e||{},t==null)return e;do{for(s=Object.getOwnPropertyNames(t),o=s.length;o-- >0;)n=s[o],(!a||a(n,t,e))&&!p[n]&&(e[n]=t[n],p[n]=!0);t=r!==!1&&Q(t)}while(t&&(!r||r(t,e))&&t!==Object.prototype);return e},Ua=(t,e,r)=>{t=String(t),(r===void 0||r>t.length)&&(r=t.length),r-=e.length;const a=t.indexOf(e,r);return a!==-1&&a===r},va=t=>{if(!t)return null;if(lt(t))return t;let e=t.length;if(!Number.isSafeInteger(e)||e<0||e>4294967295)return null;const r=new Set,a=new Set;let s=t;for(;s!=null&&r.size<e;){if(a.has(s))return null;a.add(s);const n=Q(s);if(Wt(s,n,s===t))break;Object.getOwnPropertyNames(s).forEach(p=>{const i=+p;Number.isInteger(i)&&i>=0&&i<e&&String(i)===p&&Z(s,p)&&r.add(i)}),s=n}if(r.size!==e)return null;const o=new Array(e);for(;e-- >0;)o[e]=t[e];return o},Sa=(t=>e=>t&&e instanceof t)(typeof Uint8Array<"u"&&Q(Uint8Array)),xa=(t,e)=>{const a=(t&&t[Ot]).call(t);let s;for(;(s=a.next())&&!s.done;){const o=s.value;e.call(t,o[0],o[1])}},ka=(t,e)=>{let r;const a=[];for(;(r=t.exec(e))!==null;)a.push(r);return a},Aa=$("HTMLFormElement"),Oa=t=>t.toLowerCase().replace(/[-_\s]([a-z\d])(\w*)/g,function(r,a,s){return a.toUpperCase()+s}),{propertyIsEnumerable:Ba}=Object.prototype,ja=$("RegExp"),mr=(t,e)=>{const r=Object.getOwnPropertyDescriptors(t),a={};Bt(r,(s,o)=>{let n;(n=e(s,o,t))!==!1&&(a[o]=n||s)}),Object.defineProperties(t,a)},Ta=t=>{mr(t,(e,r)=>{if(F(t)&&["arguments","caller","callee"].includes(r))return!1;const a=t[r];if(F(a)){if(e.enumerable=!1,"writable"in e){e.writable=!1;return}e.set||(e.set=()=>{throw Error("Can not rewrite read-only method '"+r+"'")})}})},La=(t,e)=>{const r={},a=s=>{s.forEach(o=>{r[o]=!0})};return lt(t)?a(t):a(String(t).split(e)),r},Da=()=>{},Ia=(t,e)=>t!=null&&Number.isFinite(t=+t)?t:e;function Ca(t){return!!(t&&F(t.append)&&t[ir]==="FormData"&&t[Ot])}const Na=t=>{const e=new WeakSet,r=a=>{if(bt(a)){if(e.has(a))return;if(ht(a))return a;if(!("toJSON"in a)){e.add(a);let s;if(la(a)){s=[];for(const o of a){const n=r(o);!ut(n)&&s.push(n)}}else s=lt(a)?[]:{},Bt(a,(o,n)=>{const p=r(o);!ut(p)&&(s[n]=p)});return e.delete(a),s}}return a};return r(t)},qa=$("AsyncFunction"),Ma=t=>t&&(bt(t)||F(t))&&F(t.then)&&F(t.catch),cr=((t,e)=>t?setImmediate:e?((r,a)=>(it.addEventListener("message",({source:s,data:o})=>{s===it&&o===r&&a.length&&a.shift()()},!1),s=>{a.push(s),it.postMessage(r,"*")}))(`axios@${Math.random()}`,[]):r=>setTimeout(r))(typeof setImmediate=="function",F(it.postMessage)),Fa=typeof queueMicrotask<"u"?queueMicrotask.bind(it):typeof process<"u"&&process.nextTick||cr,dr=t=>t!=null&&F(t[Ot]),za=t=>t!=null&&ge(t,Ot)&&dr(t),l={isArray:lt,isArrayBuffer:lr,isBuffer:ht,isFormData:ca,isArrayBufferView:Zr,isString:Yr,isNumber:ta,isBoolean:ea,isObject:bt,isPlainObject:Nt,isEmptyObject:ra,isReadableStream:fa,isRequest:ga,isResponse:ha,isHeaders:ba,isUndefined:ut,isDate:aa,isFile:sa,isReactNativeBlob:na,isReactNative:oa,isBlob:ia,isRegExp:ja,isFunction:F,isStream:ua,isURLSearchParams:da,isTypedArray:Sa,isFileList:pa,forEach:Bt,merge:le,extend:Ea,trim:wa,stripBOM:Pa,inherits:Ra,toFlatObject:_a,kindOf:he,kindOfTest:$,endsWith:Ua,toArray:va,forEachEntry:xa,matchAll:ka,isHTMLForm:Aa,hasOwnProperty:Z,hasOwnProp:Z,hasOwnInPrototypeChain:ge,getSafeProp:Gr,toSafeFlatObject:Qr,reduceDescriptors:mr,freezeMethods:Ta,toObjectSet:La,toCamelCase:Oa,noop:Da,toFiniteNumber:Ia,findKey:ya,global:it,isContextDefined:ur,isSpecCompliantForm:Ca,toJSONObject:Na,isAsyncFn:qa,isThenable:Ma,setImmediate:cr,asap:Fa,isIterable:dr,isSafeIterable:za},Ka=l.toObjectSet(["age","authorization","content-length","content-type","etag","expires","from","host","if-modified-since","if-unmodified-since","last-modified","location","max-forwards","proxy-authorization","referer","retry-after","user-agent"]),$a=t=>{const e=Object.create(null);let r,a,s;return t&&t.split(`
`).forEach(function(n){s=n.indexOf(":"),r=n.substring(0,s).trim().toLowerCase(),a=n.substring(s+1).trim();const p=l.hasOwnProp(e,r);!r||p&&l.hasOwnProp(Ka,r)||(r==="set-cookie"?p?e[r].push(a):e[r]=[a]:e[r]=p?e[r]+", "+a:a)}),e};function Wa(t){let e=0,r=t.length;for(;e<r;){const a=t.charCodeAt(e);if(a!==9&&a!==32)break;e+=1}for(;r>e;){const a=t.charCodeAt(r-1);if(a!==9&&a!==32)break;r-=1}return e===0&&r===t.length?t:t.slice(e,r)}const Ha=new RegExp("[\\u0000-\\u0008\\u000a-\\u001f\\u007f]+","g"),Va=new RegExp("[^\\u0009\\u0020-\\u007e\\u0080-\\u00ff]+","g");function be(t,e){return l.isArray(t)?t.map(r=>be(r,e)):Wa(String(t).replace(e,""))}const Ja=t=>be(t,Ha),Xa=t=>be(t,Va);function fr(t){const e=Object.create(null);return l.forEach(t.toJSON(),(r,a)=>{e[a]=Xa(r)}),e}const Oe=Symbol("internals");function Ut(t){return t&&String(t).trim().toLowerCase()}function qt(t){return t===!1||t==null?t:l.isArray(t)?t.map(qt):Ja(String(t))}function Ga(t){const e=Object.create(null),r=/([^\s,;=]+)\s*(?:=\s*([^,;]+))?/g;let a;for(;a=r.exec(t);)e[a[1]]=a[2];return e}const Qa=/^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/;function Zt(t){let e=0,r=t.length;for(;e<r;){const a=t.charCodeAt(e);if(a!==9&&a!==32)break;e+=1}for(;r>e;){const a=t.charCodeAt(r-1);if(a!==9&&a!==32)break;r-=1}return e===0&&r===t.length?t:t.slice(e,r)}function Za(t){const e=t.length-1;if(e<1||t.charCodeAt(0)!==34||t.charCodeAt(e)!==34)return t;let r="";for(let a=1;a<e;a++){const s=t.charCodeAt(a);if(s===34||s===92&&(a+=1,a>=e))return t;r+=t[a]}return r}function Ya(t){const e=Object.create(null),r=String(t);let a=0,s=!1,o=!1;function n(p){const i=Zt(r.slice(a,p)),m=i.indexOf("=");if(m<1)return;const c=Zt(i.slice(0,m));if(!Qa.test(c))return;const u=c.toLowerCase();if(u==="__proto__"||u==="constructor"||u==="prototype")return;const h=Zt(i.slice(m+1));e[u]=Za(h)}for(let p=0;p<r.length;p++){const i=r.charCodeAt(p);s?o?o=!1:i===92?o=!0:i===34&&(s=!1):i===34?s=!0:(i===44||i===59)&&(n(p),a=p+1)}return n(r.length),e}const ts=t=>/^[-_a-zA-Z0-9^`|~,!#$%&'*+.]+$/.test(t.trim()),es="__Proto__",Be=t=>t==="__proto__"?es:t;function Yt(t,e,r,a,s){if(l.isFunction(a))return a.call(t,e,r);if(s&&(e=r),!!l.isString(e)){if(l.isString(a))return e.indexOf(a)!==-1;if(l.isRegExp(a))return a.test(e)}}function rs(t){return t.trim().toLowerCase().replace(/([a-z\d])(\w*)/g,(e,r,a)=>r.toUpperCase()+a)}function as(t,e){const r=l.toCamelCase(" "+e);["get","set","has"].forEach(a=>{Object.defineProperty(t,a+r,{__proto__:null,value:function(s,o,n){return this[a].call(this,e,s,o,n)},configurable:!0})})}let I=class{constructor(e){e&&this.set(e)}set(e,r,a){const s=this;function o(p,i,m){const c=Ut(i);if(!c)return;const u=l.findKey(s,c);(!u||s[u]===void 0||m===!0||m===void 0&&s[u]!==!1)&&(s[Be(u||i)]=qt(p))}const n=(p,i)=>l.forEach(p,(m,c)=>o(m,c,i));if(l.isPlainObject(e)||e instanceof this.constructor)n(e,r);else if(l.isString(e)&&(e=e.trim())&&!ts(e))n($a(e),r);else if(l.isObject(e)&&l.isSafeIterable(e)){let p=Object.create(null),i,m;for(const c of e){if(!l.isArray(c))throw new TypeError("Object iterator must return a key-value pair");m=c[0],l.hasOwnProp(p,m)?(i=p[m],p[m]=l.isArray(i)?[...i,c[1]]:[i,c[1]]):p[m]=c[1]}n(p,r)}else e!=null&&o(r,e,a);return this}get(e,r){if(e=Ut(e),e){const a=l.findKey(this,e);if(a){const s=this[a];if(!r)return s;if(r===!0)return Ga(s);if(l.isFunction(r))return r.call(this,s,a);if(l.isRegExp(r))return r.exec(s);throw new TypeError("parser must be boolean|regexp|function")}}}has(e,r){if(e=Ut(e),e){const a=l.findKey(this,e);return!!(a&&this[a]!==void 0&&(!r||Yt(this,this[a],a,r)))}return!1}delete(e,r){const a=this;let s=!1;function o(n){if(n=Ut(n),n){const p=l.findKey(a,n);p&&(!r||Yt(a,a[p],p,r))&&(delete a[p],s=!0)}}return l.isArray(e)?e.forEach(o):o(e),s}clear(e){const r=Object.keys(this);let a=r.length,s=!1;for(;a--;){const o=r[a];(!e||Yt(this,this[o],o,e,!0))&&(delete this[o],s=!0)}return s}normalize(e){const r=this,a=Object.create(null);return l.forEach(this,(s,o)=>{const n=l.findKey(a,o);if(n){r[n]=qt(s),delete r[o];return}const p=Be(e?rs(o):String(o).trim());p!==o&&delete r[o],r[p]=qt(s),a[p]=!0}),this}concat(...e){return this.constructor.concat(this,...e)}toJSON(e){const r=Object.create(null);return l.forEach(this,(a,s)=>{a!=null&&a!==!1&&(r[s]=e&&l.isArray(a)?a.join(", "):a)}),r}[Symbol.iterator](){return Object.entries(this.toJSON())[Symbol.iterator]()}toString(){return Object.entries(this.toJSON()).map(([e,r])=>e+": "+r).join(`
`)}getSetCookie(){const e=this.get("set-cookie");return l.isArray(e)?e:e==null||e===!1?[]:[e]}get[Symbol.toStringTag](){return"AxiosHeaders"}static from(e){return e instanceof this?e:new this(e)}static parseParameters(e){return Ya(e)}static concat(e,...r){const a=new this(e);return r.forEach(s=>a.set(s)),a}static accessor(e){const a=(this[Oe]=this[Oe]={accessors:{}}).accessors,s=this.prototype;function o(n){const p=Ut(n);a[p]||(as(s,n),a[p]=!0)}return l.isArray(e)?e.forEach(o):o(e),this}};I.accessor(["Content-Type","Content-Length","Content-Encoding","Accept","Accept-Encoding","User-Agent","Authorization"]);l.reduceDescriptors(I.prototype,({value:t},e)=>{let r=e[0].toUpperCase()+e.slice(1);return{get:()=>t,set(a){this[r]=a}}});l.freezeMethods(I);const Kt="[REDACTED ****]";function ss(t){if(l.hasOwnProp(t,"toJSON"))return!0;let e=Object.getPrototypeOf(t);for(;e&&e!==Object.prototype;){if(l.hasOwnProp(e,"toJSON"))return!0;e=Object.getPrototypeOf(e)}return!1}function ns(t,e){const r=new Set(e.map(o=>String(o).toLowerCase())),a=[],s=o=>{if(o===null||typeof o!="object"||l.isBuffer(o))return o;if(a.indexOf(o)!==-1)return;o instanceof I&&(o=o.toJSON()),a.push(o);let n;if(l.isArray(o))n=[],o.forEach((p,i)=>{const m=s(p);l.isUndefined(m)||(n[i]=m)});else{if(!l.isPlainObject(o)&&ss(o))return a.pop(),o;n=Object.create(null);for(const[p,i]of Object.entries(o)){const m=r.has(p.toLowerCase())?Kt:s(i);l.isUndefined(m)||(n[p]=m)}}return a.pop(),n};return s(t)}function je(t){try{return String(t)}catch{return""}}function os(t){return t.errors.map(r=>{try{return r&&r.message?je(r.message):je(r)}catch{return""}}).filter(Boolean).join("; ")||t.name||"AggregateError"}const is=`
Caused by: `,ue=Symbol("causeStack");function ps(t,e){const r=l.hasOwnProp(t,ue)&&t[ue];return r&&e.endsWith(r)?e.length-r.length:-1}function ls(t,e){try{const r=e&&e.stack;if(typeof r!="string"||!r)return;const a=t.stack;if(typeof a!="string"||!a)return;const s=is+r;t.stack=a+s,Object.defineProperty(t,ue,{__proto__:null,value:s})}catch{}}let _=class gr extends Error{static from(e,r,a,s,o,n){let p=e.message;!p&&l.isArray(e.errors)&&e.errors.length&&(p=os(e));const i=new gr(p,r||e.code,a,s,o);return Object.defineProperty(i,"cause",{__proto__:null,value:e,writable:!0,enumerable:!1,configurable:!0}),i.name=e.name,ls(i,e),e.status!=null&&i.status==null&&(i.status=e.status),n&&Object.assign(i,n),i}constructor(e,r,a,s,o){super(e),Object.defineProperty(this,"message",{__proto__:null,value:e,enumerable:!0,writable:!0,configurable:!0}),this.name="AxiosError",this.isAxiosError=!0,r&&(this.code=r),a&&(this.config=a),s&&(this.request=s),o&&(this.response=o,this.status=o.status)}toJSON(){const e=this.config,r=e&&l.hasOwnProp(e,"redact")?e.redact:void 0,a=l.isArray(r)&&r.length>0?ns(e,r):l.toJSONObject(e);return{message:this.message,name:this.name,description:this.description,number:this.number,fileName:this.fileName,lineNumber:this.lineNumber,columnNumber:this.columnNumber,stack:this.stack,config:a,code:this.code,status:this.status}}};_.ERR_BAD_OPTION_VALUE="ERR_BAD_OPTION_VALUE";_.ERR_BAD_OPTION="ERR_BAD_OPTION";_.ECONNABORTED="ECONNABORTED";_.ETIMEDOUT="ETIMEDOUT";_.ECONNREFUSED="ECONNREFUSED";_.ERR_NETWORK="ERR_NETWORK";_.ERR_FR_TOO_MANY_REDIRECTS="ERR_FR_TOO_MANY_REDIRECTS";_.ERR_DEPRECATED="ERR_DEPRECATED";_.ERR_BAD_RESPONSE="ERR_BAD_RESPONSE";_.ERR_BAD_REQUEST="ERR_BAD_REQUEST";_.ERR_CANCELED="ERR_CANCELED";_.ERR_NOT_SUPPORT="ERR_NOT_SUPPORT";_.ERR_INVALID_URL="ERR_INVALID_URL";_.ERR_FORM_DATA_DEPTH_EXCEEDED="ERR_FORM_DATA_DEPTH_EXCEEDED";const us=null,hr=100;function me(t){return l.isPlainObject(t)||l.isArray(t)}function br(t){return l.endsWith(t,"[]")?t.slice(0,-2):t}function te(t,e,r){return t?t.concat(e).map(function(s,o){return s=br(s),!r&&o?"["+s+"]":s}).join(r?".":""):e}function ms(t){return l.isArray(t)&&!t.some(me)}const cs=l.toFlatObject(l,{},null,function(e){return/^is[A-Z]/.test(e)});function Vt(t,e,r){if(!l.isObject(t))throw new TypeError("target must be an object");e=e||new FormData;const a=(R,g)=>{const d=l.getSafeProp(r,R);return l.isUndefined(d)?g:d},s=a("metaTokens",!0),o=a("visitor")||E,n=a("dots",!1),p=a("indexes",!1),i=a("Blob")||typeof Blob<"u"&&Blob,m=a("maxDepth",hr),c=i&&l.isSpecCompliantForm(e),u=[];if(!l.isFunction(o))throw new TypeError("visitor must be a function");function h(R){if(R===null)return"";if(l.isDate(R))return R.toISOString();if(l.isBoolean(R))return R.toString();if(!c&&l.isBlob(R))throw new _("Blob is not supported. Use a Buffer instead.");if(l.isArrayBuffer(R)||l.isTypedArray(R)){if(c&&typeof i=="function")return new i([R]);throw new _("Blob is not supported. Use a Buffer instead.",_.ERR_NOT_SUPPORT)}return R}function f(R){if(R>m)throw new _("Object is too deeply nested ("+R+" levels). Max depth: "+m,_.ERR_FORM_DATA_DEPTH_EXCEEDED)}function b(R,g){if(m===1/0)return JSON.stringify(R);const d=[];return JSON.stringify(R,function(y,v){if(!l.isObject(v))return v;for(;d.length&&d[d.length-1]!==this;)d.pop();return d.push(v),f(g+d.length-1),v})}function E(R,g,d){let w=R;if(l.isReactNative(e)&&l.isReactNativeBlob(R))return e.append(te(d,g,n),h(R)),!1;if(R&&!d&&typeof R=="object"){if(l.endsWith(g,"{}"))g=s?g:g.slice(0,-2),R=b(R,1);else if(l.isArray(R)&&ms(R)||(l.isFileList(R)||l.endsWith(g,"[]"))&&(w=l.toArray(R)))return g=br(g),w.forEach(function(v,S){!(l.isUndefined(v)||v===null)&&e.append(p===!0?te([g],S,n):p===null?g:g+"[]",h(v))}),!1}return me(R)?!0:(e.append(te(d,g,n),h(R)),!1)}const P=Object.assign(cs,{defaultVisitor:E,convertValue:h,isVisitable:me});function U(R,g,d=0){if(!l.isUndefined(R)){if(f(d),u.indexOf(R)!==-1)throw new Error("Circular reference detected in "+g.join("."));u.push(R),l.forEach(R,function(y,v){(!(l.isUndefined(y)||y===null)&&o.call(e,y,l.isString(v)?v.trim():v,g,P))===!0&&U(y,g?g.concat(v):[v],d+1)}),u.pop()}}if(!l.isObject(t))throw new TypeError("data must be an object");return U(t),e}function Te(t){const e={"!":"%21","'":"%27","(":"%28",")":"%29","~":"%7E","%20":"+"};return encodeURIComponent(t).replace(/[!'()~]|%20/g,function(a){return e[a]})}function we(t,e){this._pairs=[],t&&Vt(t,this,e)}const wr=we.prototype;wr.append=function(e,r){this._pairs.push([e,r])};wr.toString=function(e){const r=e?a=>e.call(this,a,Te):Te;return this._pairs.map(function(s){return r(s[0])+"="+r(s[1])},"").join("&")};function ds(t){return encodeURIComponent(t).replace(/%3A/gi,":").replace(/%24/g,"$").replace(/%2C/gi,",").replace(/%20/g,"+")}function yr(t,e,r){if(!e)return t;t=t||"";const a=l.isFunction(r)?{serialize:r}:r,s=l.getSafeProp(a,"encode")||ds,o=l.getSafeProp(a,"serialize");let n;if(o?n=o(e,a):n=l.isURLSearchParams(e)?e.toString():new we(e,a).toString(s),n){const p=t.indexOf("#");p!==-1&&(t=t.slice(0,p)),t+=(t.indexOf("?")===-1?"?":"&")+n}return t}const vt=Symbol("internals");function Er(t){return t?t.length:0}function Le(t){if(t)for(;t.length&&t[t.length-1]===null;)t.pop()}function fs(t){return typeof t=="string"&&t!==""&&String(Number(t))===t?Number(t):t}function St(t,e){const r=t.handlers,a=Er(r);r!==e.handlersRef?(e.handlersRef=r,e.handlerEntries.clear()):a!==e.handlersLength&&(a?e.handlerEntries.forEach(function(o,n){r[o.index]!==o.handler&&e.handlerEntries.delete(n)}):e.handlerEntries.clear()),e.handlersLength=a}class De{constructor(){this.handlers=[],this[vt]={handlersRef:this.handlers,handlersLength:this.handlers.length,handlerEntries:new Map,iterationDepth:0,nextId:0}}use(e,r,a){const s={fulfilled:e,rejected:r,synchronous:a&&l.hasOwnInPrototypeChain(a,"synchronous")?a.synchronous:!1,runWhen:a&&l.hasOwnInPrototypeChain(a,"runWhen")?a.runWhen:null},o=this[vt];this.handlers==null&&(this.handlers=[]),St(this,o);const n=o.nextId++;return this.handlers.push(s),o.handlerEntries.set(n,{handler:s,index:this.handlers.length-1}),o.handlersLength=this.handlers.length,n}eject(e){const r=this[vt];St(this,r);const a=fs(e),s=r.handlerEntries.get(a);if(s){if(r.handlerEntries.delete(a),this.handlers[s.index]!==s.handler)return;this.handlers[s.index]=null,r.iterationDepth||(Le(this.handlers),r.handlersLength=this.handlers.length)}}clear(){this.handlers&&(this.handlers=[],St(this,this[vt]))}forEach(e){const r=this[vt];St(this,r),r.iterationDepth++;try{l.forEach(this.handlers,function(s){s!==null&&e(s)})}finally{--r.iterationDepth||(St(this,r),Le(this.handlers),r.handlersLength=Er(this.handlers))}}}const ye={silentJSONParsing:!0,forcedJSONParsing:!0,clarifyTimeoutError:!1,legacyInterceptorReqResOrdering:!0,advertiseZstdAcceptEncoding:!1,validateStatusUndefinedResolves:!0,encodeBasicAuthUsername:!1},gs=typeof URLSearchParams<"u"?URLSearchParams:we,hs=typeof FormData<"u"?FormData:null,bs=typeof Blob<"u"?Blob:null,ws={isBrowser:!0,classes:{URLSearchParams:gs,FormData:hs,Blob:bs},protocols:["http","https","file","blob","url","data"]},Ee=typeof window<"u"&&typeof document<"u",ce=typeof navigator=="object"&&navigator||void 0,ys=Ee&&(!ce||["ReactNative","NativeScript","NS"].indexOf(ce.product)<0),Es=typeof WorkerGlobalScope<"u"&&self instanceof WorkerGlobalScope&&typeof self.importScripts=="function",Ps=Ee&&window.location.href||"http://localhost",Rs=Object.freeze(Object.defineProperty({__proto__:null,hasBrowserEnv:Ee,hasStandardBrowserEnv:ys,hasStandardBrowserWebWorkerEnv:Es,navigator:ce,origin:Ps},Symbol.toStringTag,{value:"Module"})),L={...Rs,...ws};function _s(t,e){return Vt(t,new L.classes.URLSearchParams,{visitor:function(r,a,s,o){return L.isNode&&l.isBuffer(r)?(this.append(a,r.toString("base64")),!1):o.defaultVisitor.apply(this,arguments)},...e})}const Ie=hr;function Pr(t){if(t>Ie)throw new _("FormData field is too deeply nested ("+t+" levels). Max depth: "+Ie,_.ERR_FORM_DATA_DEPTH_EXCEEDED)}function Us(t){const e=[],r=/[^.[\]]+|\[([^.[\]]*)]/g;let a;for(;(a=r.exec(t))!==null;)Pr(e.length),e.push(a[0]==="[]"?"":a[1]||a[0]);return e}function Rr(t){const e={},r=Object.keys(t);let a;const s=r.length;let o;for(a=0;a<s;a++)o=r[a],e[o]=t[o];return e}function _r(t){if(!l.isArray(t))return t;const e=Object.keys(t);return e.length!==t.length||e.some((r,a)=>r!==String(a))?Rr(t):t}function vs(t){const e=[t];for(;e.length;){const r=e.pop();Object.keys(r).forEach(a=>{const s=r[a]=_r(r[a]);(l.isArray(s)||l.isPlainObject(s))&&e.push(s)})}return t}function Ur(t){function e(r,a,s,o){Pr(o);let n=r[o++];if(n==="__proto__")return!0;const p=Number.isFinite(+n),i=o>=r.length;return n=!n&&l.isArray(s)?s.length:n,i?(l.hasOwnProp(s,n)?(s[n]=_r(s[n]),s[n]=l.isArray(s[n])?s[n].concat(a):[s[n],a]):s[n]=a,!p):((!l.hasOwnProp(s,n)||!l.isObject(s[n]))&&(s[n]=[]),e(r,a,s[n],o)&&l.isArray(s[n])&&(s[n]=Rr(s[n])),!p)}if(l.isFormData(t)&&l.isFunction(t.entries)){const r={};return l.forEachEntry(t,(a,s)=>{e(Us(a),s,r,0)}),vs(r)}return null}const vr=Object.freeze(["get","delete","head","options","post","put","patch","purge","link","unlink","query"]),ft=(t,e)=>t!=null&&l.hasOwnProp(t,e)?t[e]:void 0;function Ss(t,e,r){if(l.isString(t))try{return(e||JSON.parse)(t),l.trim(t)}catch(a){if(a.name!=="SyntaxError")throw a}return(r||JSON.stringify)(t)}const wt={transitional:ye,adapter:["xhr","http","fetch"],transformRequest:[function(e,r){const a=r.getContentType()||"",s=a.indexOf("application/json")>-1,o=l.isObject(e);if(o&&l.isHTMLForm(e)&&(e=new FormData(e)),l.isFormData(e))return s?JSON.stringify(Ur(e)):e;if(l.isArrayBuffer(e)||l.isBuffer(e)||l.isStream(e)||l.isFile(e)||l.isBlob(e)||l.isReadableStream(e))return e;if(l.isArrayBufferView(e))return e.buffer;if(l.isURLSearchParams(e))return r.setContentType("application/x-www-form-urlencoded;charset=utf-8",!1),e.toString();let p;if(o){const i=ft(this,"formSerializer");if(a.indexOf("application/x-www-form-urlencoded")>-1)return _s(e,i).toString();if((p=l.isFileList(e))||a.indexOf("multipart/form-data")>-1){const m=ft(this,"env"),c=m&&m.FormData;return Vt(p?{"files[]":e}:e,c&&new c,i)}}return o||s?(r.setContentType("application/json",!1),Ss(e)):e}],transformResponse:[function(e){const r=ft(this,"transitional")||wt.transitional,a=r&&r.forcedJSONParsing,s=ft(this,"responseType"),o=s==="json";if(l.isResponse(e)||l.isReadableStream(e))return e;if(e&&l.isString(e)&&(a&&!s||o)){const p=!(r&&r.silentJSONParsing)&&o;try{return JSON.parse(e,ft(this,"parseReviver"))}catch(i){if(p)throw i.name==="SyntaxError"?_.from(i,_.ERR_BAD_RESPONSE,this,null,ft(this,"response")):i}}return e}],timeout:0,xsrfCookieName:"XSRF-TOKEN",xsrfHeaderName:"X-XSRF-TOKEN",maxContentLength:-1,maxBodyLength:-1,env:{FormData:L.classes.FormData,Blob:L.classes.Blob},validateStatus:function(e){return e>=200&&e<300},headers:{common:{Accept:"application/json, text/plain, */*","Content-Type":void 0}}};l.forEach(vr,t=>{wt.headers[t]={}});function ee(t,e){const r=this||wt,a=e||r,s=I.from(a.headers);let o=a.data;return l.forEach(t,function(p){o=p.call(r,o,s.normalize(),e?e.status:void 0)}),s.normalize(),o}function Sr(t){return!!(t&&t.__CANCEL__)}let jt=class extends _{constructor(e,r,a){super(e??"canceled",_.ERR_CANCELED,r,a),this.name="CanceledError",this.__CANCEL__=!0}};function xr(t,e,r){const a=r.config.validateStatus;!r.status||!a||a(r.status)?t(r):e(new _("Request failed with status code "+r.status,r.status>=400&&r.status<500?_.ERR_BAD_REQUEST:_.ERR_BAD_RESPONSE,r.config,r.request,r))}const xs=/[\t\n\r]/g;function kr(t){if(typeof t!="string")return t;let e=0;for(;e<t.length&&t.charCodeAt(e)<=32;)e++;return t.slice(e).replace(xs,"")}function re(t){const e=/^([-+\w]{1,25}):(?:\/\/)?/.exec(t);return e&&e[1].toLowerCase()||""}const Ce=t=>{try{return decodeURIComponent(t)}catch{return t}},Ar=L.hasStandardBrowserEnv?{write(t,e,r,a,s,o,n){if(typeof document>"u")return;const p=[`${t}=${encodeURIComponent(e)}`];l.isNumber(r)&&p.push(`expires=${new Date(r).toUTCString()}`),l.isString(a)&&p.push(`path=${a}`),l.isString(s)&&p.push(`domain=${s}`),o===!0&&p.push("secure"),l.isString(n)&&p.push(`SameSite=${n}`),document.cookie=p.join("; ")},read(t){if(typeof document>"u")return null;const e=document.cookie;if(!e)return null;const r=e.split(";");for(let a=0;a<r.length;a++){const s=r[a].replace(/^\s+/,""),o=s.indexOf("=");if(o!==-1&&s.slice(0,o)===t)return Ce(s.slice(o+1))}return null},async readAsync(t){try{const e=typeof window<"u"&&window.cookieStore;if(e&&l.isFunction(e.get)){const r=await e.get(t);return r?Ce(r.value):null}}catch{}return this.read(t)},remove(t){this.write(t,"",Date.now()-864e5,"/")}}:{write(){},read(){return null},async readAsync(){return null},remove(){}};function ks(t,e){t=t||10;const r=new Array(t),a=new Array(t);let s=0,o=0,n;return e=e!==void 0?e:1e3,function(i){const m=Date.now(),c=a[o];n||(n=m),r[s]=i,a[s]=m;let u=o,h=0;for(;u!==s;)h+=r[u++],u=u%t;if(s=(s+1)%t,s===o&&(o=(o+1)%t),m-n<e)return;const f=c&&m-c;return f?Math.round(h*1e3/f):void 0}}function As(t,e){let r=0,a=1e3/e,s,o;const n=(c,u=Date.now())=>{r=u,s=null,o&&(clearTimeout(o),o=null),t(...c)};return[(...c)=>{const u=Date.now(),h=u-r;h>=a?n(c,u):(s=c,o||(o=setTimeout(()=>{o=null,n(s)},a-h)))},()=>s&&n(s),(...c)=>n(c)]}const $t=(t,e,r=3)=>{let a=0;const s=ks(50,250);return As(o=>{if(!o||!l.isNumber(o.loaded))return;const n=o.loaded,p=o.lengthComputable?o.total:void 0,i=Math.max(0,p!=null?Math.min(n,p):n),m=Math.max(0,i-a),c=s(m);a=Math.max(a,i);const u={loaded:i,total:p,progress:p?i/p:void 0,bytes:m,rate:c||void 0,estimated:c&&p?(p-i)/c:void 0,event:o,lengthComputable:p!=null,[e?"download":"upload"]:!0};t(u)},r)},Ne=(t,e)=>{const r=t!=null;return[a=>e[0]({lengthComputable:r,total:t,loaded:a}),e[1]]},qe=(t,e=l.asap)=>(...r)=>e(()=>t(...r)),Os=L.hasStandardBrowserEnv?(t=>e=>(e=new URL(e,document.baseURI||L.origin),t.protocol===e.protocol&&t.host===e.host&&t.port===e.port))(new URL(L.origin)):()=>!0;function Bs(t){return typeof t!="string"?!1:/^([a-z][a-z\d+\-.]*:)?\/\//i.test(t)}function js(t,e){if(!e)return t;let r=t.length;for(;r>0&&t.charCodeAt(r-1)===47;)r--;return r===0?"/"+e.replace(/^[/\\\t\n\r]+/,""):t.slice(0,r)+"/"+e.replace(/^\/+/,"")}const Ts=/^https?:(?!\/\/)/i;function Ls(t){return t&&t.replace(/(^|&)([^=&]*=)?[^&]+/g,(e,r,a="")=>`${r}${a}${Kt}`)}function Ds(t){const e=t.replace(/^(https?:\/{0,2})[^/?#]*@/i,`$1${Kt}@`),r=e.indexOf("#"),s=(r===-1?e:e.slice(0,r)).replace(/([?&][^=&#]*=)[^&#]*/g,`$1${Kt}`);return r===-1?s:`${s}#${Ls(e.slice(r+1))}`}function Me(t,e){if(typeof t=="string"){const r=kr(t);if(Ts.test(r))throw new _(`Invalid URL ${JSON.stringify(Ds(r))}: missing "//" after protocol`,_.ERR_INVALID_URL,e)}}function Or(t,e,r,a){Me(e,a);let s=!Bs(e);return t&&(s||r===!1)?(Me(t,a),js(t,e)):e}function Is(t){const e=[{value:t}],r=new WeakSet,a=new WeakSet;for(;e.length;){const{value:s,done:o}=e.pop();if(!l.isPlainObject(s)&&!l.isArray(s))continue;if(o){r.delete(s);continue}if(r.has(s))throw new _("Circular reference detected in params",_.ERR_BAD_OPTION_VALUE);if(a.has(s))continue;a.add(s),r.add(s),e.push({value:s,done:!0});const n=Object.keys(s);Object.getOwnPropertySymbols&&Object.getOwnPropertyDescriptor&&Object.getOwnPropertySymbols(s).forEach(p=>{const i=Object.getOwnPropertyDescriptor(s,p);i&&i.enumerable&&n.push(p)}),n.forEach(p=>{if(p==="__proto__"||p==="constructor"||p==="prototype"){const i=Object.getOwnPropertyDescriptor(s,p);i&&l.hasOwnProp(i,"value")&&e.push({value:i.value})}else e.push({value:s[p]})})}}const Fe=t=>t instanceof I?{...t}:t,de=t=>Object.getOwnPropertySymbols&&Object.getOwnPropertyDescriptor?Object.keys(t).concat(Object.getOwnPropertySymbols(t).filter(e=>{const r=Object.getOwnPropertyDescriptor(t,e);return r&&r.enumerable})):Object.keys(t);function Cs(t,e){const r=[],a=new WeakMap,s={};function o(p,i){if(!l.isPlainObject(i))return l.isArray(i)?i.slice():i;const m=l.isPlainObject(p)?p:s;let c=a.get(i);if(c||(c=new WeakMap,a.set(i,c)),c.has(m))return c.get(m);const u={};return c.set(m,u),r.push({base:m,source:i,result:u}),u}const n=l.isUndefined(e)?o(void 0,t):o(t,e);for(;r.length;){const{base:p,source:i,result:m}=r.pop(),c=new Set(de(p)),u=new Set(de(i));new Set([...c,...u]).forEach(f=>{if(f==="__proto__"||f==="constructor"||f==="prototype")return;const b=u.has(f),E=b?i[f]:void 0,P=(!b||l.isPlainObject(E))&&c.has(f)?p[f]:void 0;m[f]=b?o(P,E):o(void 0,P)})}return Is(n),n}function rt(t,e,r,a){return l.isPlainObject(t)&&l.isPlainObject(e)?l.merge.call({caseless:a},t,e):l.isPlainObject(e)?l.merge({},e):l.isArray(e)?e.slice():e}function Br(t,e,r,a){if(l.isUndefined(e)){if(!l.isUndefined(t))return rt(void 0,t,r,a)}else return rt(t,e,r,a)}function ae(t,e){if(!l.isUndefined(e))return rt(void 0,e)}function B(t,e){if(l.isUndefined(e)){if(!l.isUndefined(t))return rt(void 0,t)}else return rt(void 0,e)}function Ns(t,e,r){const a=l.hasOwnProp(e,"transitional")?e.transitional:void 0;if(!l.isUndefined(a))if(l.isPlainObject(a)){if(l.hasOwnProp(a,r))return a[r]}else return;const s=l.hasOwnProp(t,"transitional")?t.transitional:void 0;if(l.isPlainObject(s)&&l.hasOwnProp(s,r))return s[r]}function fe(t,e,r,a,s){if(l.hasOwnProp(s,r))return rt(t,e);if(l.hasOwnProp(a,r))return rt(void 0,t)}function qs(t,e,r){return Br(Fe(t),Fe(e),r,!0)}const Ms=Object.freeze({__proto__:null,value:Object.prototype.hasOwnProperty,enumerable:!1,writable:!0,configurable:!0}),ze={url:ae,method:ae,data:ae,baseURL:B,transformRequest:B,transformResponse:B,params:Cs,paramsSerializer:B,timeout:B,timeoutErrorMessage:B,withCredentials:B,withXSRFToken:B,adapter:B,responseType:B,xsrfCookieName:B,xsrfHeaderName:B,onUploadProgress:B,onDownloadProgress:B,decompress:B,maxContentLength:B,maxBodyLength:B,beforeRedirect:B,transport:B,httpAgent:B,httpsAgent:B,cancelToken:B,socketPath:B,allowedSocketPaths:B,responseEncoding:B,validateStatus:fe,headers:qs};function mt(t,e){t=t||{},e=e||{};const r=Object.create(null);Object.defineProperty(r,"hasOwnProperty",Ms);const a=de({...t,...e});for(let s=0,o=a.length;s<o;s++){const n=a[s];if(n==="__proto__"||n==="constructor"||n==="prototype")continue;const p=l.hasOwnProp(ze,n)?ze[n]:Br,i=l.hasOwnProp(t,n)?t[n]:void 0,m=l.hasOwnProp(e,n)?e[n]:void 0,c=p===fe?p(i,m,n,t,e):p(i,m,n);l.isUndefined(c)&&p!==fe||(r[n]=c)}return l.hasOwnProp(e,"validateStatus")&&l.isUndefined(e.validateStatus)&&Ns(t,e,"validateStatusUndefinedResolves")===!1&&(l.hasOwnProp(t,"validateStatus")?r.validateStatus=rt(void 0,t.validateStatus):delete r.validateStatus),r}const Fs=["content-type","content-length"];function zs(t,e,r){if(r!=="content-only"){t.set(e);return}Object.entries(e||{}).forEach(([a,s])=>{Fs.includes(a.toLowerCase())&&t.set(a,s)})}const Ke=t=>encodeURIComponent(t).replace(/%([0-9A-F]{2})/gi,(e,r)=>String.fromCharCode(parseInt(r,16))),Ks=t=>Ar.read(t);function jr(t,e=Ks){const r=mt({},t),a=f=>l.hasOwnProp(r,f)?r[f]:void 0,s=a("data");let o=a("withXSRFToken");const n=a("xsrfHeaderName"),p=a("xsrfCookieName");let i=a("headers");const m=a("auth"),c=a("baseURL"),u=a("allowAbsoluteUrls"),h=a("url");if(r.headers=i=I.from(i),r.url=yr(Or(c,h,u,r),a("params"),a("paramsSerializer")),m){const f=l.getSafeProp(m,"username")||"",b=l.getSafeProp(m,"password")||"",E=a("transitional"),P=E&&l.hasOwnProp(E,"encodeBasicAuthUsername")&&E.encodeBasicAuthUsername===!0;try{i.set("Authorization","Basic "+btoa((P?Ke(f):f)+":"+(b?Ke(b):"")))}catch(U){throw _.from(U,_.ERR_BAD_OPTION_VALUE,t)}}if(l.isFormData(s)){const f=l.getSafeProp(s,"getHeaders");L.hasStandardBrowserEnv||L.hasStandardBrowserWebWorkerEnv||l.isReactNative(s)?i.setContentType(void 0):l.isFunction(f)&&zs(i,f.call(s),a("formDataHeaderPolicy"))}if(L.hasStandardBrowserEnv&&(l.isFunction(o)&&(o=o(r)),o===!0||o==null&&Os(r.url))){const b=n&&p&&e(p);b&&i.set(n,b)}return r}const $s=typeof XMLHttpRequest<"u",Ws=$s&&function(t){return new Promise(function(r,a){let s;try{const S=L.hasStandardBrowserEnv&&typeof window<"u"&&window.cookieStore;s=S&&l.isFunction(S.get)}catch{}let o;const n=jr(t,s?S=>(o=S,null):void 0);let p=n.data;const i=I.from(n.headers).normalize();let{responseType:m,onUploadProgress:c,onDownloadProgress:u}=n,h,f,b,E,P,U,R;function g(){clearTimeout(f);try{P&&P()}catch(S){setTimeout(()=>{throw S})}try{U&&U()}catch(S){setTimeout(()=>{throw S})}d&&(E&&d.removeEventListener("progress",E),d.upload&&(b&&d.upload.removeEventListener("progress",b),P&&d.upload.removeEventListener("loadend",P))),n.cancelToken&&n.cancelToken.unsubscribe(h),n.signal&&n.signal.removeEventListener("abort",h)}let d=new XMLHttpRequest;d.open(n.method.toUpperCase(),n.url,!0),d.timeout=n.timeout;function w(S){if(!d)return;if(d.status===0&&(re(kr(n.url))||re(L.origin))!=="file"&&!(d.responseURL&&d.responseURL.startsWith("file:"))){a(new _("Request aborted",_.ECONNABORTED,t,d)),g(),d=null;return}try{S?R&&R(S):U&&U()}catch(D){setTimeout(()=>{throw D})}if(!d)return;const x=I.from("getAllResponseHeaders"in d&&d.getAllResponseHeaders()),T={data:!m||m==="text"||m==="json"?d.responseText:d.response,status:d.status,statusText:d.statusText,headers:x,config:t,request:d};xr(function(M){r(M),g()},function(M){a(M),g()},T),d=null}if("onloadend"in d?d.onloadend=w:d.onreadystatechange=function(){!d||d.readyState!==4||d.status===0&&!(d.responseURL&&d.responseURL.startsWith("file:"))||setTimeout(w)},d.onabort=function(){d&&(a(new _("Request aborted",_.ECONNABORTED,t,d)),g(),d=null)},d.onerror=function(x){const j=x&&x.message?x.message:"Network Error",T=new _(j,_.ERR_NETWORK,t,d);T.event=x||null,a(T),g(),d=null},d.ontimeout=function(){if(!d)return;let x=n.timeout?"timeout of "+n.timeout+"ms exceeded":"timeout exceeded";const j=n.transitional||ye;n.timeoutErrorMessage&&(x=n.timeoutErrorMessage),a(new _(x,j.clarifyTimeoutError?_.ETIMEDOUT:_.ECONNABORTED,t,d)),g(),d=null},p===void 0&&i.setContentType(null),l.isUndefined(n.withCredentials)||(d.withCredentials=!!n.withCredentials),m&&m!=="json"&&(d.responseType=n.responseType),u&&([E,U,R]=$t(u,!0),d.addEventListener("progress",E)),c&&d.upload&&([b,P]=$t(c),d.upload.addEventListener("progress",b),d.upload.addEventListener("loadend",P)),n.cancelToken||n.signal){if(h=S=>{if(!d)return;a(!S||S.type?new jt(null,t,d):S);const x=d;g(),d=null,x.abort()},n.cancelToken&&n.cancelToken.subscribe(h),!d)return;n.signal&&(n.signal.aborted?h():n.signal.addEventListener("abort",h))}if(!d)return;const y=re(n.url);if(y&&!L.protocols.includes(y)){a(new _("Unsupported protocol "+y+":",_.ERR_BAD_REQUEST,t)),g();return}const v=()=>{d&&("setRequestHeader"in d&&l.forEach(fr(i),function(x,j){d.setRequestHeader(j,x)}),d.send(p||null))};if(o){const S=typeof performance<"u"&&l.isFunction(performance.now)?()=>performance.now():Date.now,x=d.timeout>0?S()+Number(d.timeout):void 0,j=()=>{if(!d)return;const T=d;T.ontimeout(),T.abort()};if(x!==void 0){const T=()=>{const D=x-S();D>0?f=setTimeout(T,Math.min(D,2147483647)):j()};T()}Ar.readAsync(o).then(T=>{if(d){if(x!==void 0&&S()>=x){j();return}if(T){const D=l.hasOwnProp(n,"xsrfHeaderName")&&n.xsrfHeaderName;i.set(D,T)}v()}}).catch(T=>{d&&(a(_.from(T,null,t,d)),g(),d=null)})}else v()})},Hs=(t,e)=>{if(t=t?t.filter(Boolean):[],!e&&!t.length)return;const r=new AbortController;let a=!1;const s=function(i){if(!a){a=!0,n();const m=i instanceof Error?i:this.reason;r.abort(m instanceof _?m:new jt(m instanceof Error?m.message:m))}};let o=e&&setTimeout(()=>{o=null,s(new _(`timeout of ${e}ms exceeded`,_.ETIMEDOUT))},e);const n=()=>{t&&(o&&clearTimeout(o),o=null,t.forEach(i=>{const m=l.getSafeProp(i,"unsubscribe");l.isFunction(m)?m.call(i,s):i.removeEventListener("abort",s)}),t=null)};t.forEach(i=>{if(!a){if(i.aborted){s.call(i);return}i.addEventListener("abort",s,{once:!0})}});const{signal:p}=r;return p.unsubscribe=()=>l.asap(n),p},Vs=function*(t,e){let r=t.byteLength;if(r<e){yield t;return}let a=0,s;for(;a<r;)s=a+e,yield t.slice(a,s),a=s},Js=async function*(t,e){for await(const r of Xs(t))yield*Vs(r,e)},Xs=async function*(t){if(t[Symbol.asyncIterator]){yield*t;return}const e=t.getReader();try{for(;;){const{done:r,value:a}=await e.read();if(r)break;yield a}}finally{await e.cancel()}},$e=(t,e,r,a)=>{const s=Js(t,e);let o=0,n,p=i=>{n||(n=!0,a&&a(i))};return new ReadableStream({async pull(i){try{const{done:m,value:c}=await s.next();if(m){p(),i.close();return}let u=c.byteLength;if(r){let h=o+=u;r(h)}i.enqueue(new Uint8Array(c))}catch(m){throw s.return().catch(()=>{}),p(m),m}},cancel(i){return p(i),s.return()}},{highWaterMark:2})},tt=`\r
`,We=t=>String(t).replace(/\r\n|\r|\n/g,tt),He=t=>String(t).replace(/[\r\n"]/g,e=>e==="\r"?"%0D":e===`
`?"%0A":"%22"),xt=(t,e)=>{let r=0;for(let a=0;a<t.length;a++){const s=t.charCodeAt(a);e&&(s===13||s===10)?(s===13&&t.charCodeAt(a+1)===10&&a++,r+=2):s<128?r++:s<2048?r+=2:s>=55296&&s<=56319&&t.charCodeAt(a+1)>=56320&&t.charCodeAt(a+1)<=57343?(r+=4,a++):r+=3}return r};class Mt extends TypeError{constructor(e,r){super(e),this.name="FormDataError",this.reason=r}}function Gs(t,e,r,a,s){if(!l.isFunction(e))throw new Mt("Blob is not supported","blob");if(!l.isString(s)||!/^[A-Za-z0-9'()+_,./:=? -]{1,70}$/.test(s)||/ $/.test(s))throw new Mt("Invalid multipart boundary","boundary");const o="--"+s+"--"+tt;let n=o.length;const p=[],i=c=>{if(n+c>r)throw a()};i(0);for(const[c,u]of t){const h=l.isString(u),f=h?xt(u,!0):u.size;if(!Number.isFinite(f)||f<0)throw new Mt("Unsupported FormData part size","part");i(f+xt(c,!0)+(!h&&u.name?xt(u.name,!1):0)+(!h&&u.type?xt(u.type,!1):0));let b="--"+s+tt+'Content-Disposition: form-data; name="'+He(We(c))+'"';h||(b+='; filename="'+He(l.isString(u.name)?u.name:"blob")+'"'+tt+"Content-Type: "+String(u.type||"application/octet-stream").replace(/[\r\n]/g,"")),b+=tt+tt;const E=xt(b,!1)+f+tt.length;i(E),n+=E,p.push({header:b,value:u,isString:h})}const m=[];for(const c of p)m.push(c.header,c.isString?We(c.value):c.value,tt);return m.push(o),new e(m,{type:"multipart/form-data; boundary="+s})}function Qs(t,e,r,a,s){if(!l.isFunction(e))throw new _("Blob is not supported",_.ERR_NOT_SUPPORT);if(s===void 0)if(l.isFunction(L.generateString))s="axios-"+L.generateString(36,"0123456789abcdef");else{const o=l.global.crypto;if(!o||!l.isFunction(o.getRandomValues))throw new _("Random byte generation is not supported",_.ERR_NOT_SUPPORT);const n=new Uint8Array(18);o.getRandomValues(n),s="axios-"+Array.from(n,p=>("0"+p.toString(16)).slice(-2)).join("")}try{return Gs(t,e,r,a,s)}catch(o){if(o instanceof Mt){const n=o.reason==="boundary"?_.ERR_BAD_OPTION_VALUE:_.ERR_BAD_REQUEST;throw new _(o.message,n)}throw o}}const Ve=t=>t>=48&&t<=57||t>=65&&t<=70||t>=97&&t<=102,Tr=(t,e,r)=>e+2<r&&Ve(t.charCodeAt(e+1))&&Ve(t.charCodeAt(e+2)),Je=t=>t<=57?t-48:(t&223)-55,Zs=t=>t>=65&&t<=90||t>=97&&t<=122||t>=48&&t<=57||t===43||t===47||t===45||t===95,Ys=t=>t===9||t===10||t===12||t===13||t===32,tn=t=>{const e=Math.floor(t/4),r=t%4;return e*3+(r===2?1:r===3?2:0)},en=t=>{const e=t.length;let r=0;return e>0&&t.charCodeAt(e-1)===61&&(r++,e>1&&t.charCodeAt(e-2)===61&&r++),Math.floor((e-r)*3/4)},rn=t=>{const e=t.length;let r=0,a=0,s=!1;for(let o=0;o<e;o++){let n=t.charCodeAt(o);if(n===37&&Tr(t,o,e)&&(n=Je(t.charCodeAt(o+1))*16+Je(t.charCodeAt(o+2)),o+=2),!Ys(n)){if(n===61){a++;continue}if(!Zs(n)||a>0){s=!0;continue}r++}}return s||a>2||a>0&&(r+a)%4!==0||r%4===1?en(t):tn(r)},an=(t,e,r)=>{if(!t||typeof t!="string"||!/^data:/i.test(t))return 0;const a=t.indexOf(",");if(a<0)return 0;const s=t.slice(5,a),o=t.slice(a+1);if(r.test(s))return e(o);let p=0;for(let i=0,m=o.length;i<m;i++){const c=o.charCodeAt(i);if(c===37&&Tr(o,i,m))p+=1,i+=2;else if(c<128)p+=1;else if(c<2048)p+=2;else if(c>=55296&&c<=56319&&i+1<m){const u=o.charCodeAt(i+1);u>=56320&&u<=57343?(p+=4,i++):p+=3}else p+=3}return p};function sn(t){const e=typeof t=="string"?t.indexOf("#"):-1;return an(e===-1?t:t.slice(0,e),rn,/; *base64[\t\n\f\r ]*$/i)}const Pe="1.22.0",Xe=64*1024,Ge={cache:"default",redirect:"follow",referrer:"about:client",referrerPolicy:"",mode:"cors",integrity:"",keepalive:!1,priority:"auto",window:null},{isFunction:gt}=l,nn=t=>encodeURIComponent(t).replace(/%([0-9A-F]{2})/gi,(e,r)=>String.fromCharCode(parseInt(r,16))),Qe=t=>{if(!l.isString(t))return t;try{return decodeURIComponent(t)}catch{return t}},It=(t,...e)=>{try{return!!t(...e)}catch{return!1}},Lr=t=>{try{if(t!==null&&(typeof t=="object"||typeof t=="function")){const e=t.then;gt(e)&&e.call(t,void 0,l.noop)}}catch{}},on=t=>{if(t!=null)try{const e=t.cancel;gt(e)&&Lr(e.call(t))}catch{}},pn=t=>{const e=t.indexOf("://");let r=t;return e!==-1&&(r=r.slice(e+3)),r.includes("@")||r.includes(":")},ln=t=>{const e=l.global!==void 0&&l.global!==null?l.global:globalThis,{ReadableStream:r,TextEncoder:a}=e;t=l.merge.call({skipUndefined:!0},{Request:e.Request,Response:e.Response,Blob:e.Blob},t);const s=l.hasOwnProp(t,"fetch")?t.fetch:void 0,{Request:o,Response:n,Blob:p}=t,i=s?gt(s):typeof fetch=="function",m=gt(o),c=gt(n);if(!i)return!1;const u=i&&gt(r),h=i&&(typeof a=="function"?(g=>d=>g.encode(d))(new a):async g=>new Uint8Array(await new o(g).arrayBuffer())),f=m&&u&&It(()=>{let g=!1;const d=new o(L.origin,{body:new r,method:"POST",get duplex(){return g=!0,"half"}}),w=d.headers.has("Content-Type");return d.body!=null&&Lr(d.body.cancel()),g&&!w}),b=c&&u&&It(()=>{const g=new n("").body;try{return l.isReadableStream(g)}finally{on(g)}}),E=Object.assign(Object.create(null),Ge);m&&!It(()=>new o(L.origin,E))&&(delete E.cache,It(()=>new o(L.origin,E))||(E.cache=Ge.cache));const P={stream:b&&(g=>g.body)};i&&["text","arrayBuffer","blob","formData","stream"].forEach(g=>{!P[g]&&(P[g]=(d,w)=>{let y=d&&d[g];if(y)return y.call(d);throw new _(`Response type '${g}' is not supported`,_.ERR_NOT_SUPPORT,w)})});const U=async g=>{if(g==null)return 0;if(l.isBlob(g))return g.size;if(l.isArrayBufferView(g)||l.isArrayBuffer(g))return g.byteLength;if(l.isURLSearchParams(g)&&(g=g+""),l.isString(g))return(await h(g)).byteLength},R=async(g,d)=>{const w=l.toFiniteNumber(g.getContentLength());return w??U(d)};return async g=>{let{url:d,method:w,data:y,signal:v,cancelToken:S,timeout:x,onDownloadProgress:j,onUploadProgress:T,responseType:D,headers:M,withCredentials:W="same-origin",fetchOptions:ct,maxContentLength:V,maxBodyLength:yt,maxRedirects:Wr}=jr(g);const Et=l.isNumber(V)&&V>-1,Pt=l.isNumber(yt)&&yt>-1,Re=A=>l.hasOwnProp(g,A)?g[A]:void 0;let _e=s||fetch;D=D?(D+"").toLowerCase():"text";let Y=Hs([v,S&&S.toAbortSignal()],x),N=null;const at=Y&&Y.unsubscribe&&(()=>{Y.unsubscribe()});let st,Rt=null,Xt=null;const Gt=()=>new _("Request body larger than maxBodyLength limit",_.ERR_BAD_REQUEST,g,N);try{let A;const K=Re("auth");if(K){const k=l.getSafeProp(K,"username")||"",q=l.getSafeProp(K,"password")||"";A={username:k,password:q}}let z;if(pn(d)){if(z=new URL(d,L.origin),!A&&(z.username||z.password)){const k=Qe(z.username),q=Qe(z.password);A={username:k,password:q}}(z.username||z.password)&&(z.username="",z.password="",d=z.href)}if(A&&(M.delete("authorization"),M.set("Authorization","Basic "+btoa(nn((A.username||"")+":"+(A.password||""))))),Et&&z&&z.protocol==="data:"&&sn(z.href)>V)throw new _("maxContentLength size of "+V+" exceeded",_.ERR_BAD_RESPONSE,g,N);const Tt=l.isSpecCompliantForm(y)&&I.from(Re("headers")).getContentType();let Lt;if(l.isString(Tt)&&/^multipart\/form-data(?:\s*;|$)/i.test(Tt.trim())){const k=I.parseParameters(Tt);l.hasOwnProp(k,"boundary")&&(Lt=k.boundary)}if(l.isSpecCompliantForm(y)&&w!=="get"&&w!=="head"&&(Pt||T&&f||Lt!==void 0)&&(y=Qs(y,p,Pt?yt:1/0,Gt,Lt),M.setContentType(Lt===void 0?y.type:Tt),st=y.size),Pt&&w!=="get"&&w!=="head"){const k=await U(y);if(typeof k=="number"&&isFinite(k)&&(st=k,k>yt))throw Gt()}const Dt=Pt&&(l.isReadableStream(y)||l.isStream(y)),Ue=(k,q,dt)=>$e(k,Xe,nt=>{if(Pt&&nt>yt)throw Rt=Gt();q&&q(nt)},dt);if(f&&w!=="get"&&w!=="head"&&(T||Dt)){if(st=st??await R(M,y),st!==0||Dt){let k=new o(d,{method:"POST",body:y,duplex:"half"}),q;if(l.isFormData(y)&&(q=k.headers.get("content-type"))&&M.setContentType(q),k.body){const[dt,nt]=T&&Ne(st,$t(qe(T)))||[];y=Ue(k.body,dt,nt)}}}else if(Dt&&!m&&u&&w!=="get"&&w!=="head")y=Ue(y);else if(Dt&&m&&!f&&w!=="get"&&w!=="head")throw new _("Stream request bodies are not supported by the current fetch implementation",_.ERR_NOT_SUPPORT,g,N);l.isString(W)||(W=W?"include":"omit");const Hr=m&&"credentials"in o.prototype;if(l.isFormData(y)){const k=M.getContentType();k&&/^multipart\/form-data/i.test(k)&&!/boundary=/i.test(k)&&M.delete("content-type")}M.set("User-Agent","axios/"+Pe,!1);const H=ct==null?ct:Object.assign(Object.create(null),ct);H&&(delete H.body,delete H.headers,delete H.method,delete H.signal,delete H.duplex,delete H.credentials);const J=Object.assign(Object.create(null),H,{signal:Y,method:w.toUpperCase(),headers:fr(M.normalize()),body:y,duplex:"half",credentials:Hr?W:void 0});m&&(l.forEach(E,(k,q)=>{J[q]===void 0&&(J[q]=k)}),J.signal===void 0&&(J.signal=null),J.body===void 0&&(J.body=null)),Wr===0&&(J.redirect="manual",H&&(H.redirect="manual")),N=m&&new o(d,J);let X=await(m?_e(N,H):_e(d,J));const ve=I.from(X.headers);if(Et){const k=l.toFiniteNumber(ve.getContentLength());if(k!=null&&k>V)throw new _("maxContentLength size of "+V+" exceeded",_.ERR_BAD_RESPONSE,g,N)}const Qt=b&&(D==="stream"||D==="response");if(b&&X.body&&(j||Et||Qt&&at)){const k={};["status","statusText","headers"].forEach(_t=>{k[_t]=X[_t]});const q=l.toFiniteNumber(ve.getContentLength()),[dt,nt]=j&&Ne(q,$t(qe(j),!0))||[];let Se=0;const Vr=_t=>{if(Et&&(Se=_t,Se>V))throw Xt=new _("maxContentLength size of "+V+" exceeded",_.ERR_BAD_RESPONSE,g,N);dt&&dt(_t)};X=new n($e(X.body,Xe,Vr,()=>{nt&&nt(),at&&at()}),k)}D=D||"text";let G=await P[l.findKey(P,D)||"text"](X,g);if(Et&&!b&&!Qt){let k;if(G!=null&&(typeof G.byteLength=="number"?k=G.byteLength:typeof G.size=="number"?k=G.size:typeof G=="string"&&(k=typeof a=="function"?new a().encode(G).byteLength:G.length)),typeof k=="number"&&k>V)throw new _("maxContentLength size of "+V+" exceeded",_.ERR_BAD_RESPONSE,g,N)}return!Qt&&at&&at(),await new Promise((k,q)=>{xr(k,q,{data:G,headers:I.from(X.headers),status:X.status,statusText:X.statusText,config:g,request:N})})}catch(A){if(at&&at(),Y&&Y.aborted&&Y.reason instanceof _){const K=Y.reason;throw K.config=g,N&&(K.request=N),A!==K&&Object.defineProperty(K,"cause",{__proto__:null,value:A,writable:!0,enumerable:!1,configurable:!0}),K}if(Rt)throw N&&!Rt.request&&(Rt.request=N),Rt;if(Xt)throw Xt;if(A instanceof _)throw N&&!A.request&&(A.request=N),A;if(A&&A.name==="TypeError"&&/Load failed|fetch/i.test(A.message)){const K=new _("Network Error",_.ERR_NETWORK,g,N,A&&A.response);throw Object.defineProperty(K,"cause",{__proto__:null,value:A.cause||A,writable:!0,enumerable:!1,configurable:!0}),K}throw _.from(A,A&&A.code,g,N,A&&A.response)}}},un=new Map,Dr=new WeakSet,mn=t=>{const e=ln(t);return e&&Dr.add(e),e},cn=t=>Dr.has(t),Ir=t=>{const e=Object.create(null),r=t&&l.hasOwnProp(t,"env")&&t.env;["fetch","Request","Response","Blob"].forEach(f=>{r&&l.hasOwnProp(r,f)&&(e[f]=r[f])});const{fetch:a,Request:s,Response:o,Blob:n}=e,p=[s,o,a,n];let i=p.length,m=i,c,u,h=un;for(;m--;)c=p[m],u=h.get(c),u===void 0&&h.set(c,u=m?new Map:mn(e)),h=u;return u};Ir();const kt={http:us,xhr:Ws,fetch:{get:Ir}};l.forEach(kt,(t,e)=>{if(t){try{Object.defineProperty(t,"name",{__proto__:null,value:e})}catch{}Object.defineProperty(t,"adapterName",{__proto__:null,value:e})}});const Ze=t=>`- ${t}`,dn=t=>l.isFunction(t)||t===null||t===!1;function fn(t,e){t=l.isArray(t)?t:[t];const{length:r}=t;let a,s;const o={};for(let n=0;n<r;n++){a=t[n];let p;if(s=a,!dn(a)&&(s=kt[(p=String(a)).toLowerCase()],s===void 0))throw new _(`Unknown adapter '${p}'`);if(s&&(l.isFunction(s)||(s=s.get(e))))break;o[p||"#"+n]=s}if(!s){const n=Object.entries(o).map(([i,m])=>`adapter ${i} `+(m===!1?"is not supported by the environment":"is not available in the build"));let p=r?n.length>1?`since :
`+n.map(Ze).join(`
`):" "+Ze(n[0]):"as no adapter specified";throw new _("There is no suitable adapter to dispatch the request "+p,_.ERR_NOT_SUPPORT)}return s}function gn(t){return!!t&&(t===kt.xhr||t===kt.http||cn(t))}const At={getAdapter:fn,isBuiltinAdapter:gn,adapters:kt};function Cr(t,e){const r=l.getSafeProp(t,"url");if(r!=null||l.getSafeProp(t,"baseURL"))return;const a=e(),s=At.adapters.http;if(!(s&&a===s&&l.getSafeProp(t,"socketPath"))&&At.isBuiltinAdapter(a))throw new _(`Invalid URL: url cannot be ${r===null?"null":"undefined"} when baseURL is not set`,_.ERR_INVALID_URL,t)}function se(t){if(t.cancelToken&&t.cancelToken.throwIfRequested(),t.signal&&t.signal.aborted)throw new jt(null,t)}function hn(){return typeof performance<"u"&&l.isFunction(performance.now)?()=>performance.now():Date.now}function Ye(t,e){return Math.max(0,Math.round(t()-e))}function ne(t){const e=l.toSafeFlatObject(t);se(e),e.headers=I.from(l.getSafeProp(e,"headers")),e.data=ee.call(e,e.transformRequest),["post","put","patch"].indexOf(e.method)!==-1&&e.headers.setContentType("application/x-www-form-urlencoded",!1);const r=At.getAdapter(e.adapter||wt.adapter,e);Cr(e,()=>r);const a=hn(),s=a();return r(e).then(function(n){se(e),n.duration=Ye(a,s),e.response=n;try{n.data=ee.call(e,e.transformResponse,n)}finally{delete e.response}return n.headers=I.from(n.headers),n},function(n){if(!Sr(n)&&(se(e),n&&n.response)){n.response.duration=Ye(a,s),e.response=n.response;try{n.response.data=ee.call(e,e.transformResponse,n.response)}finally{delete e.response}n.response.headers=I.from(n.response.headers)}return Promise.reject(n)})}const Jt={};["object","boolean","number","function","string","symbol"].forEach((t,e)=>{Jt[t]=function(a){return typeof a===t||"a"+(e<1?"n ":" ")+t}});const tr={};Jt.transitional=function(e,r,a){function s(o,n){return"[Axios v"+Pe+"] Transitional option '"+o+"'"+n+(a?". "+a:"")}return(o,n,p)=>{if(e===!1)throw new _(s(n," has been removed"+(r?" in "+r:"")),_.ERR_DEPRECATED);return r&&!tr[n]&&(tr[n]=!0,console.warn(s(n," has been deprecated since v"+r+" and will be removed in the near future"))),e?e(o,n,p):!0}};Jt.spelling=function(e){return(r,a)=>(console.warn(`${a} is likely a misspelling of ${e}`),!0)};function bn(t,e,r){if(typeof t!="object"||t===null)throw new _("options must be an object",_.ERR_BAD_OPTION_VALUE);const a=Object.keys(t);let s=a.length;for(;s-- >0;){const o=a[s],n=Object.prototype.hasOwnProperty.call(e,o)?e[o]:void 0;if(n){const p=t[o],i=p===void 0||n(p,o,t);if(i!==!0)throw new _("option "+o+" must be "+i,_.ERR_BAD_OPTION_VALUE);continue}if(r!==!0)throw new _("Unknown option "+o,_.ERR_BAD_OPTION)}}const Ft={assertOptions:bn,validators:Jt},C=Ft.validators,oe=t=>{if(t==null||l.isPlainObject(t)||t instanceof I)return!0;try{return l.isObject(t)&&l.getSafeProp(t,Symbol.toStringTag)==="AxiosHeaders"&&["toJSON","set","get","has","delete","clear","normalize","concat","toString",Symbol.iterator].every(e=>l.isFunction(l.getSafeProp(t,e)))}catch{return!1}};let pt=class{constructor(e){this.defaults=e||{},this.interceptors={request:new De,response:new De}}async request(e,r){try{return await this._request(e,r)}catch(a){if(a instanceof Error)try{let s={};Error.captureStackTrace?Error.captureStackTrace(s):s=new Error;const o=s.stack;let n="";if(typeof o=="string"){const p=o.indexOf(`
`);n=p===-1?"":o.slice(p+1)}if(!a.stack)a.stack=n;else if(n){const p=n.indexOf(`
`),i=p===-1?-1:n.indexOf(`
`,p+1),m=i===-1?n:n.slice(i+1),c=String(a.stack),u=ps(a,c),h=u===-1?c:c.slice(0,u),f=u===-1?"":c.slice(u);h.endsWith(m)||(a.stack=h+`
`+n+f)}}catch{}throw a}}_request(e,r){typeof e=="string"?(r=r||{},r.url=e):r=e||{},r=mt(this.defaults,r);const{transitional:a,paramsSerializer:s,headers:o}=r;a!==void 0&&Ft.assertOptions(a,{silentJSONParsing:C.transitional(C.boolean),forcedJSONParsing:C.transitional(C.boolean),clarifyTimeoutError:C.transitional(C.boolean),legacyInterceptorReqResOrdering:C.transitional(C.boolean),advertiseZstdAcceptEncoding:C.transitional(C.boolean),validateStatusUndefinedResolves:C.transitional(C.boolean),encodeBasicAuthUsername:C.transitional(C.boolean)},!1),s!=null&&(l.isFunction(s)?r.paramsSerializer={serialize:s}:Ft.assertOptions(s,{encode:C.function,serialize:C.function},!0)),r.allowAbsoluteUrls!==void 0||(l.hasOwnProp(this.defaults,"allowAbsoluteUrls")&&this.defaults.allowAbsoluteUrls!==void 0?r.allowAbsoluteUrls=this.defaults.allowAbsoluteUrls:r.allowAbsoluteUrls=!0),Ft.assertOptions(r,{baseUrl:C.spelling("baseURL"),withXsrfToken:C.spelling("withXSRFToken")},!0),r.method=(l.getSafeProp(r,"method")||l.getSafeProp(this.defaults,"method")||"get").toLowerCase();const n=l.getSafeProp(o,"common"),p=l.getSafeProp(o,r.method),i=o&&l.merge(oe(n)?n:void 0,oe(p)?p:void 0);o&&l.forEach(vr.concat("common"),P=>{oe(l.getSafeProp(o,P))&&delete o[P]}),r.headers=I.concat(i,o);const m=[];let c=!0;this.interceptors.request.forEach(function(U){if(typeof U.runWhen=="function"&&U.runWhen(r)===!1)return;c=c&&U.synchronous;const R=r.transitional||ye;R&&R.legacyInterceptorReqResOrdering?m.unshift(U.fulfilled,U.rejected):m.push(U.fulfilled,U.rejected)});const u=[];this.interceptors.response.forEach(function(U){u.push(U.fulfilled,U.rejected)});let h,f=0,b;if(!c){const P=[ne.bind(this),void 0];for(P.unshift(...m),P.push(...u),b=P.length,h=Promise.resolve(r);f<b;)h=h.then(P[f++],P[f++]);return h}b=m.length;let E=r;for(;f<b;){const P=m[f++],U=m[f++];try{E=P?P(E):E}catch(R){if(!U){h=Promise.reject(R);break}try{const g=U.call(this,R);l.isThenable(g)&&(h=Promise.resolve(g).then(()=>ne.call(this,E)))}catch(g){h=Promise.reject(g)}break}}if(!h)try{h=ne.call(this,E)}catch(P){h=Promise.reject(P)}for(f=0,b=u.length;f<b;)h=h.then(u[f++],u[f++]);return h}getUri(e){e=mt(this.defaults,e),Cr(e,()=>At.getAdapter(e.adapter||wt.adapter,e));const r=Or(e.baseURL,e.url,e.allowAbsoluteUrls,e);return yr(r,e.params,e.paramsSerializer)}};l.forEach(["delete","get","head","options"],function(e){pt.prototype[e]=async function(r,a){return this.request(mt(a||{},{method:e,url:r,data:a&&l.hasOwnProp(a,"data")?a.data:void 0}))}});l.forEach(["post","put","patch","query"],function(e){function r(a){return async function(o,n,p){return this.request(mt(p||{},{method:e,headers:a?{"Content-Type":"multipart/form-data"}:{},url:o,data:n}))}}pt.prototype[e]=r(),e!=="query"&&(pt.prototype[e+"Form"]=r(!0))});let wn=class Nr{constructor(e){if(typeof e!="function")throw new TypeError("executor must be a function.");let r;this.promise=new Promise(function(o){r=o});const a=this;this.promise.then(s=>{if(!a._listeners)return;let o=a._listeners.length;for(;o-- >0;)a._listeners[o](s);a._listeners=null}),this.promise.then=s=>{let o;const n=new Promise(p=>{a.subscribe(p),o=p}).then(s);return n.cancel=function(){a.unsubscribe(o)},n},e(function(o,n,p){a.reason||(a.reason=new jt(o,n,p),r(a.reason))})}throwIfRequested(){if(this.reason)throw this.reason}subscribe(e){if(this.reason){e(this.reason);return}this._listeners?this._listeners.push(e):this._listeners=[e]}unsubscribe(e){if(!this._listeners)return;const r=this._listeners.indexOf(e);r!==-1&&this._listeners.splice(r,1)}toAbortSignal(){const e=new AbortController,r=a=>{e.abort(a)};return this.subscribe(r),e.signal.unsubscribe=()=>this.unsubscribe(r),e.signal}static source(){let e;return{token:new Nr(function(s){e=s}),cancel:e}}};function yn(t){return function(r){return t.apply(null,r)}}function En(t){return l.isObject(t)&&t.isAxiosError===!0}const zt={Continue:100,SwitchingProtocols:101,Processing:102,EarlyHints:103,Ok:200,Created:201,Accepted:202,NonAuthoritativeInformation:203,NoContent:204,ResetContent:205,PartialContent:206,MultiStatus:207,AlreadyReported:208,ImUsed:226,MultipleChoices:300,MovedPermanently:301,Found:302,SeeOther:303,NotModified:304,UseProxy:305,Unused:306,TemporaryRedirect:307,PermanentRedirect:308,BadRequest:400,Unauthorized:401,PaymentRequired:402,Forbidden:403,NotFound:404,MethodNotAllowed:405,NotAcceptable:406,ProxyAuthenticationRequired:407,RequestTimeout:408,Conflict:409,Gone:410,LengthRequired:411,PreconditionFailed:412,PayloadTooLarge:413,ContentTooLarge:413,UriTooLong:414,UnsupportedMediaType:415,RangeNotSatisfiable:416,ExpectationFailed:417,ImATeapot:418,MisdirectedRequest:421,UnprocessableEntity:422,UnprocessableContent:422,Locked:423,FailedDependency:424,TooEarly:425,UpgradeRequired:426,PreconditionRequired:428,TooManyRequests:429,RequestHeaderFieldsTooLarge:431,UnavailableForLegalReasons:451,InternalServerError:500,NotImplemented:501,BadGateway:502,ServiceUnavailable:503,GatewayTimeout:504,HttpVersionNotSupported:505,VariantAlsoNegotiates:506,InsufficientStorage:507,LoopDetected:508,NotExtended:510,NetworkAuthenticationRequired:511,WebServerReturnsAnUnknownError:520,WebServerIsDown:521,ConnectionTimedOut:522,OriginIsUnreachable:523,TimeoutOccurred:524,SslHandshakeFailed:525,InvalidSslCertificate:526};Object.entries(zt).forEach(([t,e])=>{zt[e]===void 0&&(zt[e]=t)});function qr(t){const e=new pt(t),r=or(pt.prototype.request,e);return l.extend(r,pt.prototype,e,{allOwnKeys:!0}),l.extend(r,e,null,{allOwnKeys:!0}),r.create=function(s){return qr(mt(t,s))},r}const O=qr(wt);O.Axios=pt;O.CanceledError=jt;O.CancelToken=wn;O.isCancel=Sr;O.VERSION=Pe;O.toFormData=Vt;O.AxiosError=_;O.Cancel=O.CanceledError;O.all=function(e){return Promise.all(e)};O.spread=yn;O.isAxiosError=En;O.mergeConfig=mt;O.AxiosHeaders=I;O.formToJSON=t=>Ur(l.isHTMLForm(t)?new FormData(t):t);O.getAdapter=At.getAdapter;O.HttpStatusCode=zt;O.default=O;const{Axios:Ln,AxiosError:Dn,CanceledError:In,isCancel:Cn,CancelToken:Nn,VERSION:qn,all:Mn,Cancel:Fn,isAxiosError:zn,spread:Kn,toFormData:$n,AxiosHeaders:Wn,HttpStatusCode:Hn,formToJSON:Vn,getAdapter:Jn,mergeConfig:Xn,create:Gn}=O;class ie extends Error{constructor(e,r){super(e),this.name="ParseError",this.type=r.type,this.field=r.field,this.value=r.value,this.line=r.line}}const er=10,Pn=13,ot=32;function pe(t){}function Rn(t){if(typeof t=="function")throw new TypeError("`config` must be an object, got a function instead. Did you mean `createParser({onEvent: fn})`?");const{onEvent:e=pe,onError:r=pe,onRetry:a=pe,onComment:s,maxBufferSize:o}=t,n=[];let p=0,i=!0,m,c="",u=0,h,f=!1;function b(w){if(f)throw new Error("Cannot feed parser: it was terminated after exceeding the configured max buffer size. Call `reset()` to resume parsing.");if(i&&(i=!1,w.charCodeAt(0)===239&&w.charCodeAt(1)===187&&w.charCodeAt(2)===191&&(w=w.slice(3))),n.length===0){const S=P(w);S!==""&&(n.push(S),p=S.length),E();return}if(w.indexOf(`
`)===-1&&w.indexOf("\r")===-1){n.push(w),p+=w.length,E();return}n.push(w);const y=n.join("");n.length=0,p=0;const v=P(y);v!==""&&(n.push(v),p=v.length),E()}function E(){o!==void 0&&(p+c.length<=o||(f=!0,n.length=0,p=0,m=void 0,c="",u=0,h=void 0,r(new ie(`Buffered data exceeded max buffer size of ${o} characters`,{type:"max-buffer-size-exceeded"}))))}function P(w){let y=0;if(w.indexOf("\r")===-1){let v=w.indexOf(`
`,y);for(;v!==-1;){if(y===v){u>0&&e({id:m,event:h,data:c}),m=void 0,c="",u=0,h=void 0,y=v+1,v=w.indexOf(`
`,y);continue}const S=w.charCodeAt(y);if(rr(w,y,S)){const x=w.charCodeAt(y+5)===ot?y+6:y+5,j=w.slice(x,v);if(u===0&&w.charCodeAt(v+1)===er){e({id:m,event:h,data:j}),m=void 0,c="",h=void 0,y=v+2,v=w.indexOf(`
`,y);continue}c=u===0?j:`${c}
${j}`,u++}else ar(w,y,S)?h=w.slice(w.charCodeAt(y+6)===ot?y+7:y+6,v)||void 0:U(w,y,v);y=v+1,v=w.indexOf(`
`,y)}return w.slice(y)}for(;y<w.length;){const v=w.indexOf("\r",y),S=w.indexOf(`
`,y);let x=-1;if(v!==-1&&S!==-1?x=v<S?v:S:v!==-1?v===w.length-1?x=-1:x=v:S!==-1&&(x=S),x===-1)break;U(w,y,x),y=x+1,w.charCodeAt(y-1)===Pn&&w.charCodeAt(y)===er&&y++}return w.slice(y)}function U(w,y,v){if(y===v){g();return}const S=w.charCodeAt(y);if(rr(w,y,S)){const W=w.charCodeAt(y+5)===ot?y+6:y+5,ct=w.slice(W,v);c=u===0?ct:`${c}
${ct}`,u++;return}if(ar(w,y,S)){h=w.slice(w.charCodeAt(y+6)===ot?y+7:y+6,v)||void 0;return}if(S===105&&w.charCodeAt(y+1)===100&&w.charCodeAt(y+2)===58){const W=w.slice(w.charCodeAt(y+3)===ot?y+4:y+3,v);W.includes("\0")||(m=W);return}if(S===58){if(s){const W=w.slice(y,v);s(W.slice(w.charCodeAt(y+1)===ot?2:1))}return}const x=w.slice(y,v),j=x.indexOf(":");if(j===-1){R(x,"",x);return}const T=x.slice(0,j),D=x.charCodeAt(j+1)===ot?2:1,M=x.slice(j+D);R(T,M,x)}function R(w,y,v){switch(w){case"event":h=y||void 0;break;case"data":c=u===0?y:`${c}
${y}`,u++;break;case"id":y.includes("\0")||(m=y);break;case"retry":/^\d+$/.test(y)?a(parseInt(y,10)):r(new ie(`Invalid \`retry\` value: "${y}"`,{type:"invalid-retry",value:y,line:v}));break;default:r(new ie(`Unknown field "${w.length>20?`${w.slice(0,20)}…`:w}"`,{type:"unknown-field",field:w,value:y,line:v}));break}}function g(){u>0&&e({id:m,event:h,data:c}),m=void 0,c="",u=0,h=void 0}function d(w={}){if(w.consume&&n.length>0){const y=n.join("");U(y,0,y.length)}i=!0,m=void 0,c="",u=0,h=void 0,n.length=0,p=0,f=!1}return{feed:b,reset:d}}function rr(t,e,r){return r===100&&t.charCodeAt(e+1)===97&&t.charCodeAt(e+2)===116&&t.charCodeAt(e+3)===97&&t.charCodeAt(e+4)===58}function ar(t,e,r){return r===101&&t.charCodeAt(e+1)===118&&t.charCodeAt(e+2)===101&&t.charCodeAt(e+3)===110&&t.charCodeAt(e+4)===116&&t.charCodeAt(e+5)===58}const _n=new Map([[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string|undefined} params.options.size 图片像素尺寸，如 1024x1024；自动时未设置
 * @param {string|undefined} params.options.ratio 原始图片比例，如 16:9 或 1024:768；协议支持的比例由脚本转换
 * @param {string|undefined} params.options.resolution 图片预设分辨率档位，如 1K、2K、4K；自定义尺寸未设置，由脚本按需推导
 * @param {string|undefined} params.options.quality 图片质量
 * @param {number} params.options.count 生成图片数量
 * @param {string|undefined} params.options.background transparent 表示透明背景
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Array<string|{url:string}|{b64_json:string}>>} 图片 URL / data URL 数组，或包含 url / b64_json 的对象数组
 */
async function main(params) {
    const { model, prompt, images, apiKey, options, utils } = params;
    // 图片生成与编辑；参考图存在时使用编辑请求。
    const { size, count } = options;
    const quality = ["low", "medium", "high", "xhigh", "max"].includes(options.quality) ? options.quality : undefined;
    const background = options.background === "transparent" ? "transparent" : undefined;
    // 沿用此调用方式原有的尺寸约束，其他脚本自行决定支持的尺寸。
    if (size) {
        const [width, height] = size.split("x").map(Number);
        if (
            !Number.isInteger(width) ||
            !Number.isInteger(height) ||
            width <= 0 ||
            height <= 0 ||
            width % 16 ||
            height % 16 ||
            Math.max(width, height) > 3840 ||
            Math.max(width, height) / Math.min(width, height) > 3 ||
            width * height < 655360 ||
            width * height > 8294400
        ) {
            throw new Error("unsupported image size");
        }
    }
    const fields = {
        model,
        prompt,
        n: count,
        output_format: "png",
    };
    if (size) {
        fields.size = size;
    }
    if (quality) {
        fields.quality = quality;
    }
    if (background) {
        fields.background = background;
    }
    if (!model.includes("gpt-image")) {
        fields.response_format = "b64_json";
    }
    let data;
    if (images.length) {
        const form = new FormData();
        for (const [key, value] of Object.entries(fields)) {
            form.set(key, String(value));
        }
        const field = images.length > 1 ? "image[]" : "image";
        for (const image of images) {
            form.append(field, await utils.toBlob(image), "ref.png");
        }
        data = await utils.request({
            method: "post",
            url: utils.http.url("/images/edits"),
            headers: { Authorization: "Bearer " + apiKey },
            data: form,
            timeout: 600000,
        });
    } else {
        data = await utils.request({
            method: "post",
            url: utils.http.url("/images/generations"),
            headers: { Authorization: "Bearer " + apiKey },
            data: fields,
            timeout: 600000,
        });
    }
    if (data.error || (data.code !== undefined && data.code !== 0)) {
        const detail = typeof data.error === "string" ? data.error : data.error?.message || data.message;
        throw new Error(detail ? "image request failed: " + detail : "image request failed");
    }
    return data.data || data.images || data.results;
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,apiKey:o,options:n,utils:p}=e,{size:i,count:m}=n,c=["low","medium","high","xhigh","max"].includes(n.quality)?n.quality:void 0,u=n.background==="transparent"?"transparent":void 0;if(i){const[b,E]=i.split("x").map(Number);if(!Number.isInteger(b)||!Number.isInteger(E)||b<=0||E<=0||b%16||E%16||Math.max(b,E)>3840||Math.max(b,E)/Math.min(b,E)>3||b*E<655360||b*E>8294400)throw new Error("unsupported image size")}const h={model:r,prompt:a,n:m,output_format:"png"};i&&(h.size=i),c&&(h.quality=c),u&&(h.background=u),r.includes("gpt-image")||(h.response_format="b64_json");let f;if(s.length){const b=new FormData;for(const[P,U]of Object.entries(h))b.set(P,String(U));const E=s.length>1?"image[]":"image";for(const P of s)b.append(E,await p.toBlob(P),"ref.png");f=await p.request({method:"post",url:p.http.url("/images/edits"),headers:{Authorization:"Bearer "+o},data:b,timeout:6e5})}else f=await p.request({method:"post",url:p.http.url("/images/generations"),headers:{Authorization:"Bearer "+o},data:h,timeout:6e5});if(f.error||f.code!==void 0&&f.code!==0){const b=typeof f.error=="string"?f.error:f.error?.message||f.message;throw new Error(b?"image request failed: "+b:"image request failed")}return f.data||f.images||f.results}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {object|undefined} params.tools 聊天使用的画布工具；存在时 messages 使用 AI SDK ModelMessage 格式
 * @param {function(string, object=):Promise<object>} params.utils.runTextAgent 使用 responses / chat-completions / anthropic / gemini 协议返回 {text,messages}，保留工具调用上下文；第二个参数提供协议专属 providerOptions 和 maxOutputTokens
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<string|{text:string,messages:Array<object>}>} 普通文本返回字符串；工具模式返回 runTextAgent 结果
 */
async function main(params) {
    if (params.tools) {
        const reasoningModel = params.reasoningEffort !== "auto";
        return params.utils.runTextAgent("responses", {
            providerOptions: {
                openai: {
                    store: false,
                    // 只有用户明确选择思考层级时才按推理模型发送 reasoning，避免不支持的网关直接拒绝请求。
                    ...(reasoningModel ? { forceReasoning: true, systemMessageMode: "system", reasoningEffort: params.reasoningEffort, reasoningSummary: "detailed" } : {}),
                },
            },
        });
    }

    const { model, messages, apiKey, reasoningEffort, utils } = params;
    // Responses 流式文本；onDelta 接收截至目前的完整文本。
    const input = messages.map(({ role, content }) => ({
        role,
        content: Array.isArray(content)
            ? content.map((part) =>
                  part.type === "text"
                      ? {
                            type: "input_text",
                            text: part.text,
                        }
                      : {
                            type: "input_image",
                            image_url: part.image_url.url,
                        },
              )
            : content,
    }));
    let text = "";
    await utils.stream(
        {
            url: utils.http.url("/responses"),
            headers: { Authorization: "Bearer " + apiKey },
            data: {
                model,
                input,
                stream: true,
                ...(reasoningEffort === "auto" ? {} : { reasoning: { effort: reasoningEffort } }),
            },
        },
        (event) => {
            if (
                event.error ||
                event.type === "error" ||
                event.type === "response.failed" ||
                event.type === "response.incomplete"
            ) {
                throw new Error("text request failed");
            }
            if (event.type === "response.output_text.delta") {
                text += event.delta;
            }
            if (!text && event.type === "response.output_text.done") {
                text = event.text;
            }
            const response = event.response || event;
            if (response.error) {
                throw new Error("text request failed");
            }
            if (!text && response.output) {
                text = response.output
                    .flatMap((item) => (item.type === "message" ? item.content : []))
                    .filter((part) => part.type === "output_text")
                    .map((part) => part.text)
                    .join("");
            }
            if (text) {
                utils.onDelta(text);
            }
        },
    );
    return text;
}`,(()=>{async function t(e){if(e.tools){const m=e.reasoningEffort!=="auto";return e.utils.runTextAgent("responses",{providerOptions:{openai:{store:!1,...m?{forceReasoning:!0,systemMessageMode:"system",reasoningEffort:e.reasoningEffort,reasoningSummary:"detailed"}:{}}}})}const{model:r,messages:a,apiKey:s,reasoningEffort:o,utils:n}=e,p=a.map(({role:m,content:c})=>({role:m,content:Array.isArray(c)?c.map(u=>u.type==="text"?{type:"input_text",text:u.text}:{type:"input_image",image_url:u.image_url.url}):c}));let i="";return await n.stream({url:n.http.url("/responses"),headers:{Authorization:"Bearer "+s},data:{model:r,input:p,stream:!0,...o==="auto"?{}:{reasoning:{effort:o}}}},m=>{if(m.error||m.type==="error"||m.type==="response.failed"||m.type==="response.incomplete")throw new Error("text request failed");m.type==="response.output_text.delta"&&(i+=m.delta),!i&&m.type==="response.output_text.done"&&(i=m.text);const c=m.response||m;if(c.error)throw new Error("text request failed");!i&&c.output&&(i=c.output.flatMap(u=>u.type==="message"?u.content:[]).filter(u=>u.type==="output_text").map(u=>u.text).join("")),i&&n.onDelta(i)}),i}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const { model, prompt, images, videos, audios, taskId, options, utils } = params;
    // taskId 为空时创建任务；有值时查询一次，应用负责持续查询与恢复。
    function unwrap(payload) {
        if (taskId && (payload.status === "failed" || payload.status === "cancelled")) {
            return payload;
        }
        if (
            payload.error ||
            (payload.code !== undefined && payload.code !== 0 && payload.code !== "0")
        ) {
            throw new Error("video request failed");
        }
        return payload.code !== undefined ? payload.data : payload;
    }
    if (taskId) {
        const state = unwrap(await utils.http.get("/videos/" + encodeURIComponent(taskId)));
        if (state.status === "failed" || state.status === "cancelled") {
            return { status: "failed" };
        }
        const url =
            state.video_url ||
            state.result_url ||
            state.url ||
            state.content?.video_url ||
            state.content?.url;
        if (url) {
            return {
                status: "completed",
                result: { url },
            };
        }
        if (state.status === "completed") {
            return {
                status: "completed",
                result: await utils.http.get("/videos/" + encodeURIComponent(taskId) + "/content", {
                    responseType: "blob",
                }),
            };
        }
        return { status: "pending" };
    }
    // 标准 Videos 仅上传一个 input_reference 文件；多素材请选对应协议。
    if (images.length > 1 || videos.length || audios.length) {
        throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
    }
    const form = new FormData();
    form.set("model", model);
    form.set("prompt", prompt);
    form.set("seconds", options.seconds);
    if (options.size) {
        form.set("size", options.size);
    }
    if (images.length) {
        form.append("input_reference", await utils.toBlob(images[0]), "reference.png");
    }
    const created = unwrap(await utils.http.post("/videos", form));
    return { id: created.id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,utils:m}=e;function c(f){if(p&&(f.status==="failed"||f.status==="cancelled"))return f;if(f.error||f.code!==void 0&&f.code!==0&&f.code!=="0")throw new Error("video request failed");return f.code!==void 0?f.data:f}if(p){const f=c(await m.http.get("/videos/"+encodeURIComponent(p)));if(f.status==="failed"||f.status==="cancelled")return{status:"failed"};const b=f.video_url||f.result_url||f.url||f.content?.video_url||f.content?.url;return b?{status:"completed",result:{url:b}}:f.status==="completed"?{status:"completed",result:await m.http.get("/videos/"+encodeURIComponent(p)+"/content",{responseType:"blob"})}:{status:"pending"}}if(s.length>1||o.length||n.length)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");const u=new FormData;return u.set("model",r),u.set("prompt",a),u.set("seconds",i.seconds),i.size&&u.set("size",i.size),s.length&&u.append("input_reference",await m.toBlob(s[0]),"reference.png"),{id:c(await m.http.post("/videos",u)).id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const { model, prompt, images, videos, audios, taskId, options, utils } = params;
    // taskId 为空时创建任务；有值时查询一次，应用负责持续查询与恢复。
    function unwrap(payload) {
        if (taskId && (payload.status === "failed" || payload.status === "cancelled")) {
            return payload;
        }
        if (
            payload.error ||
            (payload.code !== undefined && payload.code !== 0 && payload.code !== "0")
        ) {
            throw new Error("video request failed");
        }
        return payload.code !== undefined ? payload.data : payload;
    }
    if (taskId) {
        const state = unwrap(await utils.http.get("/videos/" + encodeURIComponent(taskId)));
        if (state.status === "failed" || state.status === "cancelled") {
            return { status: "failed" };
        }
        const url =
            state.video_url ||
            state.result_url ||
            state.url ||
            state.content?.video_url ||
            state.content?.url;
        if (url) {
            return {
                status: "completed",
                result: { url },
            };
        }
        if (state.status === "completed") {
            return {
                status: "completed",
                result: await utils.http.get("/videos/" + encodeURIComponent(taskId) + "/content", {
                    responseType: "blob",
                }),
            };
        }
        return { status: "pending" };
    }
    const { seconds, size, resolution, ratio, generateAudio, watermark, mode } = options;
    const form = new FormData();
    for (const [key, value] of Object.entries({
        model,
        prompt,
        seconds,
        size: size || "1280x720",
        resolution_name: resolution,
        generate_audio: generateAudio,
        watermark,
        mode,
    })) {
        form.set(key, String(value));
    }
    if (ratio && ratio !== "auto") {
        form.set("ratio", ratio);
    }
    for (let i = 0; i < images.length; i++) {
        const blob = await utils.toBlob(images[i]);
        const field = mode === "frames" ? (i === 0 ? "first_frame" : "last_frame") : "image[]";
        form.append(field, blob, "ref.png");
        form.append("images", blob, "ref.png");
    }
    for (const url of videos) {
        form.append("video[]", await utils.toBlob(url), "ref.mp4");
    }
    for (const url of audios) {
        form.append("audio[]", await utils.toBlob(url), "ref.mp3");
    }
    const created = unwrap(await utils.http.post("/videos", form));
    return { id: created.id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,utils:m}=e;function c(d){if(p&&(d.status==="failed"||d.status==="cancelled"))return d;if(d.error||d.code!==void 0&&d.code!==0&&d.code!=="0")throw new Error("video request failed");return d.code!==void 0?d.data:d}if(p){const d=c(await m.http.get("/videos/"+encodeURIComponent(p)));if(d.status==="failed"||d.status==="cancelled")return{status:"failed"};const w=d.video_url||d.result_url||d.url||d.content?.video_url||d.content?.url;return w?{status:"completed",result:{url:w}}:d.status==="completed"?{status:"completed",result:await m.http.get("/videos/"+encodeURIComponent(p)+"/content",{responseType:"blob"})}:{status:"pending"}}const{seconds:u,size:h,resolution:f,ratio:b,generateAudio:E,watermark:P,mode:U}=i,R=new FormData;for(const[d,w]of Object.entries({model:r,prompt:a,seconds:u,size:h||"1280x720",resolution_name:f,generate_audio:E,watermark:P,mode:U}))R.set(d,String(w));b&&b!=="auto"&&R.set("ratio",b);for(let d=0;d<s.length;d++){const w=await m.toBlob(s[d]),y=U==="frames"?d===0?"first_frame":"last_frame":"image[]";R.append(y,w,"ref.png"),R.append("images",w,"ref.png")}for(const d of o)R.append("video[]",await m.toBlob(d),"ref.mp4");for(const d of n)R.append("audio[]",await m.toBlob(d),"ref.mp3");return{id:c(await m.http.post("/videos",R)).id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.voice 音色
 * @param {string} params.options.format 音频格式
 * @param {string} params.options.speed 语速
 * @param {string} params.options.instructions 朗读风格要求
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Blob|string|object>} 音频 Blob、URL、data URL、Base64 或 {url} / {b64_json}
 */
async function main(params) {
    const { model, prompt, options, utils } = params;
    const { instructions } = options;
    const voices = ["alloy", "ash", "ballad", "coral", "echo", "fable", "nova", "onyx", "sage", "shimmer", "verse", "marin", "cedar"];
    const formats = ["mp3", "wav", "opus", "aac", "flac", "pcm"];
    const voice = voices.includes(options.voice) ? options.voice : "alloy";
    const format = formats.includes(options.format) ? options.format : "mp3";
    const value = Number(options.speed);
    const speed = Number.isFinite(value) ? Math.max(0.25, Math.min(4, Number(value.toFixed(2)))) : 1;
    return await utils.http.post(
        "/audio/speech",
        {
            model,
            input: prompt,
            voice,
            response_format: format,
            speed: Number(speed),
            ...(instructions ? { instructions } : {}),
        },
        { responseType: "blob" },
    );
}`,(()=>{async function t(e){const{model:r,prompt:a,options:s,utils:o}=e,{instructions:n}=s,p=["alloy","ash","ballad","coral","echo","fable","nova","onyx","sage","shimmer","verse","marin","cedar"],i=["mp3","wav","opus","aac","flac","pcm"],m=p.includes(s.voice)?s.voice:"alloy",c=i.includes(s.format)?s.format:"mp3",u=Number(s.speed),h=Number.isFinite(u)?Math.max(.25,Math.min(4,Number(u.toFixed(2)))):1;return await o.http.post("/audio/speech",{model:r,input:a,voice:m,response_format:c,speed:Number(h),...n?{instructions:n}:{}},{responseType:"blob"})}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string|undefined} params.options.size 图片像素尺寸，如 1024x1024；自动时未设置
 * @param {string|undefined} params.options.ratio 原始图片比例，如 16:9 或 1024:768；协议支持的比例由脚本转换
 * @param {string|undefined} params.options.resolution 图片预设分辨率档位，如 1K、2K、4K；自定义尺寸未设置，由脚本按需推导
 * @param {string|undefined} params.options.quality 图片质量
 * @param {number} params.options.count 生成图片数量
 * @param {string|undefined} params.options.background transparent 表示透明背景
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Array<string|{url:string}|{b64_json:string}>>} 图片 URL / data URL 数组，或包含 url / b64_json 的对象数组
 */
async function main(params) {
    const { model, prompt, images, apiKey, options, utils } = params;
    const content = [
        {
            type: "text",
            text: prompt,
        },
        ...(await Promise.all(
            images.map(async (url) => ({
                type: "image_url",
                image_url: { url: url.startsWith("blob:") ? await utils.toDataUrl(url) : url },
            })),
        )),
    ];
    // image_config 是兼容服务的扩展字段，比例和分辨率由服务支持情况决定。
    const imageConfig = {
        ...(options.ratio ? { aspect_ratio: options.ratio } : {}),
        ...(options.resolution ? { image_size: options.resolution } : {}),
    };
    const results = await Promise.all(
        Array.from({ length: options.count }, async () => {
            const response = await utils.request({
                method: "post",
                url: utils.http.url("/chat/completions"),
                headers: { Authorization: "Bearer " + apiKey },
                timeout: 600000,
                data: {
                    model,
                    messages: [
                        {
                            role: "user",
                            content,
                        },
                    ],
                    modalities: ["text", "image"],
                    stream: false,
                    ...(Object.keys(imageConfig).length ? { image_config: imageConfig } : {}),
                },
            });
            if (response.error) {
                throw new Error("image request failed");
            }
            const urls = [];
            for (const choice of response.choices) {
                if (
                    choice.finish_reason === "length" ||
                    choice.finish_reason === "content_filter" ||
                    choice.message.refusal
                ) {
                    throw new Error("image request failed");
                }
                const message = choice.message;
                const parts =
                    typeof message.content === "string"
                        ? [
                              {
                                  type: "text",
                                  text: message.content,
                              },
                          ]
                        : message.content || [];
                for (const part of [...(message.images || []), ...parts]) {
                    if (part.type === "image_url") {
                        urls.push(part.image_url.url);
                    }
                    if (part.type === "text") {
                        urls.push(...(await utils.markdownImages(part.text)));
                    }
                }
            }
            if (!urls.length) {
                throw new Error("image request failed");
            }
            return [...new Set(urls)];
        }),
    );
    return results.flat();
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,apiKey:o,options:n,utils:p}=e,i=[{type:"text",text:a},...await Promise.all(s.map(async u=>({type:"image_url",image_url:{url:u.startsWith("blob:")?await p.toDataUrl(u):u}})))],m={...n.ratio?{aspect_ratio:n.ratio}:{},...n.resolution?{image_size:n.resolution}:{}};return(await Promise.all(Array.from({length:n.count},async()=>{const u=await p.request({method:"post",url:p.http.url("/chat/completions"),headers:{Authorization:"Bearer "+o},timeout:6e5,data:{model:r,messages:[{role:"user",content:i}],modalities:["text","image"],stream:!1,...Object.keys(m).length?{image_config:m}:{}}});if(u.error)throw new Error("image request failed");const h=[];for(const f of u.choices){if(f.finish_reason==="length"||f.finish_reason==="content_filter"||f.message.refusal)throw new Error("image request failed");const b=f.message,E=typeof b.content=="string"?[{type:"text",text:b.content}]:b.content||[];for(const P of[...b.images||[],...E])P.type==="image_url"&&h.push(P.image_url.url),P.type==="text"&&h.push(...await p.markdownImages(P.text))}if(!h.length)throw new Error("image request failed");return[...new Set(h)]}))).flat()}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string|undefined} params.options.size 图片像素尺寸，如 1024x1024；自动时未设置
 * @param {string|undefined} params.options.ratio 原始图片比例，如 16:9 或 1024:768；协议支持的比例由脚本转换
 * @param {string|undefined} params.options.resolution 图片预设分辨率档位，如 1K、2K、4K；自定义尺寸未设置，由脚本按需推导
 * @param {string|undefined} params.options.quality 图片质量
 * @param {number} params.options.count 生成图片数量
 * @param {string|undefined} params.options.background transparent 表示透明背景
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Array<string|{url:string}|{b64_json:string}>>} 图片 URL / data URL 数组，或包含 url / b64_json 的对象数组
 */
async function main(params) {
    const { model, prompt, images, apiKey, options, utils } = params;
    const { size, count } = options;
    const quality = ["low", "medium", "high", "xhigh", "max"].includes(options.quality) ? options.quality : undefined;
    const background = options.background === "transparent" ? "transparent" : undefined;
    const content = [
        {
            type: "input_text",
            text: prompt,
        },
        ...(await Promise.all(
            images.map(async (url) => ({
                type: "input_image",
                image_url: url.startsWith("blob:") ? await utils.toDataUrl(url) : url,
            })),
        )),
    ];
    // model 使用渠道中配置的主模型；图片由 image_generation 工具生成。
    const tool = {
        type: "image_generation",
        output_format: "png",
        ...(size ? { size } : {}),
        ...(quality ? { quality } : {}),
        ...(background ? { background } : {}),
    };
    const results = await Promise.all(
        Array.from({ length: count }, async () => {
            const response = await utils.request({
                method: "post",
                url: utils.http.url("/responses"),
                headers: { Authorization: "Bearer " + apiKey },
                timeout: 600000,
                data: {
                    model,
                    input: [
                        {
                            role: "user",
                            content,
                        },
                    ],
                    tools: [tool],
                    tool_choice: { type: "image_generation" },
                    stream: false,
                },
            });
            if (response.error || response.status !== "completed") {
                throw new Error("image request failed");
            }
            const outputs = response.output.filter((item) => item.type === "image_generation_call");
            if (
                !outputs.length ||
                outputs.some((item) => item.status !== "completed" || !item.result)
            ) {
                throw new Error("image request failed");
            }
            return outputs.map((item) => "data:image/png;base64," + item.result);
        }),
    );
    return results.flat();
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,apiKey:o,options:n,utils:p}=e,{size:i,count:m}=n,c=["low","medium","high","xhigh","max"].includes(n.quality)?n.quality:void 0,u=n.background==="transparent"?"transparent":void 0,h=[{type:"input_text",text:a},...await Promise.all(s.map(async E=>({type:"input_image",image_url:E.startsWith("blob:")?await p.toDataUrl(E):E})))],f={type:"image_generation",output_format:"png",...i?{size:i}:{},...c?{quality:c}:{},...u?{background:u}:{}};return(await Promise.all(Array.from({length:m},async()=>{const E=await p.request({method:"post",url:p.http.url("/responses"),headers:{Authorization:"Bearer "+o},timeout:6e5,data:{model:r,input:[{role:"user",content:h}],tools:[f],tool_choice:{type:"image_generation"},stream:!1}});if(E.error||E.status!=="completed")throw new Error("image request failed");const P=E.output.filter(U=>U.type==="image_generation_call");if(!P.length||P.some(U=>U.status!=="completed"||!U.result))throw new Error("image request failed");return P.map(U=>"data:image/png;base64,"+U.result)}))).flat()}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {object|undefined} params.tools 聊天使用的画布工具；存在时 messages 使用 AI SDK ModelMessage 格式
 * @param {function(string, object=):Promise<object>} params.utils.runTextAgent 使用 responses / chat-completions / anthropic / gemini 协议返回 {text,messages}，保留工具调用上下文；第二个参数提供协议专属 providerOptions 和 maxOutputTokens
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<string|{text:string,messages:Array<object>}>} 普通文本返回字符串；工具模式返回 runTextAgent 结果
 */
async function main(params) {
    if (params.tools) {
        return params.utils.runTextAgent("chat-completions", {
            providerOptions: {
                openai: {
                    store: false,
                    ...(params.reasoningEffort !== "auto" ? { reasoningEffort: params.reasoningEffort } : {}),
                },
            },
        });
    }

    const { model, messages, apiKey, reasoningEffort, utils } = params;
    const input = await Promise.all(
        messages.map(async (message) => ({
            ...message,
            content: Array.isArray(message.content)
                ? await Promise.all(
                      message.content.map(async (part) =>
                          part.type === "image_url" && part.image_url.url.startsWith("blob:")
                              ? {
                                    ...part,
                                    image_url: {
                                        ...part.image_url,
                                        url: await utils.toDataUrl(part.image_url.url),
                                    },
                                }
                              : part,
                      ),
                  )
                : message.content,
        })),
    );
    let text = "";
    let completed = false;
    await utils.stream(
        {
            url: utils.http.url("/chat/completions"),
            headers: { Authorization: "Bearer " + apiKey },
            data: {
                model,
                messages: input,
                stream: true,
                ...(reasoningEffort === "auto" ? {} : { reasoning_effort: reasoningEffort }),
            },
        },
        (event) => {
            if (event.error) {
                throw new Error("text request failed");
            }
            const choice = event.choices?.[0];
            if (!choice) {
                return;
            }
            if (choice.finish_reason === "length") {
                throw new Error("SCRIPT_TEXT_INCOMPLETE");
            }
            if (
                choice.finish_reason === "content_filter" ||
                choice.message?.refusal ||
                choice.delta?.refusal
            ) {
                throw new Error("text request failed");
            }
            if (choice.delta?.content) {
                text += choice.delta.content;
            }
            if (choice.message?.content) {
                text = choice.message.content;
            }
            if (choice.finish_reason === "stop") {
                completed = true;
            }
            if (text) {
                utils.onDelta(text);
            }
        },
    );
    if (!completed) {
        throw new Error("SCRIPT_TEXT_INCOMPLETE");
    }
    return text;
}`,(()=>{async function t(e){if(e.tools)return e.utils.runTextAgent("chat-completions",{providerOptions:{openai:{store:!1,...e.reasoningEffort!=="auto"?{reasoningEffort:e.reasoningEffort}:{}}}});const{model:r,messages:a,apiKey:s,reasoningEffort:o,utils:n}=e,p=await Promise.all(a.map(async c=>({...c,content:Array.isArray(c.content)?await Promise.all(c.content.map(async u=>u.type==="image_url"&&u.image_url.url.startsWith("blob:")?{...u,image_url:{...u.image_url,url:await n.toDataUrl(u.image_url.url)}}:u)):c.content})));let i="",m=!1;if(await n.stream({url:n.http.url("/chat/completions"),headers:{Authorization:"Bearer "+s},data:{model:r,messages:p,stream:!0,...o==="auto"?{}:{reasoning_effort:o}}},c=>{if(c.error)throw new Error("text request failed");const u=c.choices?.[0];if(u){if(u.finish_reason==="length")throw new Error("SCRIPT_TEXT_INCOMPLETE");if(u.finish_reason==="content_filter"||u.message?.refusal||u.delta?.refusal)throw new Error("text request failed");u.delta?.content&&(i+=u.delta.content),u.message?.content&&(i=u.message.content),u.finish_reason==="stop"&&(m=!0),i&&n.onDelta(i)}}),!m)throw new Error("SCRIPT_TEXT_INCOMPLETE");return i}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.voice 音色
 * @param {string} params.options.format 音频格式
 * @param {string} params.options.speed 语速
 * @param {string} params.options.instructions 朗读风格要求
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Blob|string|object>} 音频 Blob、URL、data URL、Base64 或 {url} / {b64_json}
 */
async function main(params) {
    const { model, prompt, options, utils } = params;
    const { instructions } = options;
    const voices = ["alloy", "ash", "ballad", "coral", "echo", "fable", "nova", "onyx", "sage", "shimmer", "verse", "marin", "cedar"];
    const formats = ["mp3", "wav", "opus", "aac", "flac", "pcm"];
    const voice = voices.includes(options.voice) ? options.voice : "alloy";
    const format = formats.includes(options.format) ? options.format : "mp3";
    const value = Number(options.speed);
    const speed = Number.isFinite(value) ? Math.max(0.25, Math.min(4, Number(value.toFixed(2)))) : 1;
    const response = await utils.http.post("/chat/completions", {
        model,
        modalities: ["text", "audio"],
        audio: {
            voice,
            format: format === "pcm" ? "pcm16" : format,
        },
        stream: false,
        messages: [
            {
                role: "system",
                content: [
                    "Read the user's text aloud verbatim. Do not answer or explain it.",
                    "Speak at " + speed + " times normal speaking speed.",
                    instructions,
                ]
                    .filter(Boolean)
                    .join("\\n"),
            },
            {
                role: "user",
                content: prompt,
            },
        ],
    });
    if (response.error) {
        throw new Error("audio request failed");
    }
    const choice = response.choices[0];
    if (choice.finish_reason !== "stop" || choice.message.refusal) {
        throw new Error("audio request failed");
    }
    if (choice.message.audio?.data) {
        return { data: choice.message.audio.data };
    }
    if (typeof choice.message.content === "string") {
        const links = await utils.markdownLinks(choice.message.content);
        const url = links.find((link) =>
            /^https?:\\/\\//i.test(link)
            && /\\.(mp3|wav|opus|ogg|aac|flac|pcm|m4a|webm)$/i.test(new URL(link).pathname)
        );
        if (url) {
            return { url };
        }
    }
    throw new Error("SCRIPT_AUDIO_RESULT_MISSING");
}`,(()=>{async function t(e){const{model:r,prompt:a,options:s,utils:o}=e,{instructions:n}=s,p=["alloy","ash","ballad","coral","echo","fable","nova","onyx","sage","shimmer","verse","marin","cedar"],i=["mp3","wav","opus","aac","flac","pcm"],m=p.includes(s.voice)?s.voice:"alloy",c=i.includes(s.format)?s.format:"mp3",u=Number(s.speed),h=Number.isFinite(u)?Math.max(.25,Math.min(4,Number(u.toFixed(2)))):1,f=await o.http.post("/chat/completions",{model:r,modalities:["text","audio"],audio:{voice:m,format:c==="pcm"?"pcm16":c},stream:!1,messages:[{role:"system",content:["Read the user's text aloud verbatim. Do not answer or explain it.","Speak at "+h+" times normal speaking speed.",n].filter(Boolean).join(`
`)},{role:"user",content:a}]});if(f.error)throw new Error("audio request failed");const b=f.choices[0];if(b.finish_reason!=="stop"||b.message.refusal)throw new Error("audio request failed");if(b.message.audio?.data)return{data:b.message.audio.data};if(typeof b.message.content=="string"){const P=(await o.markdownLinks(b.message.content)).find(U=>/^https?:\/\//i.test(U)&&/\.(mp3|wav|opus|ogg|aac|flac|pcm|m4a|webm)$/i.test(new URL(U).pathname));if(P)return{url:P}}throw new Error("SCRIPT_AUDIO_RESULT_MISSING")}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {object|undefined} params.tools 聊天使用的画布工具；存在时 messages 使用 AI SDK ModelMessage 格式
 * @param {function(string, object=):Promise<object>} params.utils.runTextAgent 使用 responses / chat-completions / anthropic / gemini 协议返回 {text,messages}，保留工具调用上下文；第二个参数提供协议专属 providerOptions 和 maxOutputTokens
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<string|{text:string,messages:Array<object>}>} 普通文本返回字符串；工具模式返回 runTextAgent 结果
 */
async function main(params) {
    if (params.tools) {
        return params.utils.runTextAgent("anthropic", {
            maxOutputTokens: 16384,
            providerOptions: params.reasoningEffort === "auto" ? undefined : {
                anthropic: { thinking: { type: "adaptive" }, effort: params.reasoningEffort },
            },
        });
    }

    const { model, messages, apiKey, utils } = params;
    const system = messages
        .filter((message) => message.role === "system")
        .flatMap((message) =>
            typeof message.content === "string"
                ? [
                      {
                          type: "text",
                          text: message.content,
                      },
                  ]
                : message.content,
        );
    const input = await Promise.all(
        messages
            .filter((message) => message.role !== "system")
            .map(async ({ role, content }) => ({
                role,
                content:
                    typeof content === "string"
                        ? content
                        : await Promise.all(
                              content.map(async (part) => {
                                  if (part.type === "text") {
                                      return part;
                                  }
                                  const url = part.image_url.url;
                                  if (url.startsWith("https:") || url.startsWith("http:")) {
                                      return {
                                          type: "image",
                                          source: {
                                              type: "url",
                                              url,
                                          },
                                      };
                                  }
                                  const dataUrl = await utils.toDataUrl(url);
                                  const [metadata, data] = dataUrl.split(",");
                                  return {
                                      type: "image",
                                      source: {
                                          type: "base64",
                                          media_type: metadata.slice(5, metadata.indexOf(";")),
                                          data,
                                      },
                                  };
                              }),
                          ),
            })),
    );
    let text = "";
    let completed = false;
    await utils.stream(
        {
            url: utils.http.url("/messages"),
            headers: {
                "x-api-key": apiKey,
                "anthropic-version": "2023-06-01",
                "anthropic-dangerous-direct-browser-access": "true",
            },
            data: {
                model,
                messages: input,
                ...(system.length ? { system } : {}),
                max_tokens: 16384,
                stream: true,
            },
        },
        (event) => {
            if (event.type === "error" || event.error) {
                throw new Error("text request failed");
            }
            const stopReason =
                event.type === "message_delta" ? event.delta.stop_reason : event.stop_reason;
            if (stopReason === "max_tokens" || stopReason === "model_context_window_exceeded") {
                throw new Error("SCRIPT_TEXT_INCOMPLETE");
            }
            if (stopReason && stopReason !== "end_turn" && stopReason !== "stop_sequence") {
                throw new Error("text request failed");
            }
            if (event.type === "content_block_start" && event.content_block.type === "text") {
                text += event.content_block.text;
            }
            if (event.type === "content_block_delta" && event.delta.type === "text_delta") {
                text += event.delta.text;
            }
            if (event.type === "message") {
                text = event.content
                    .filter((part) => part.type === "text")
                    .map((part) => part.text)
                    .join("");
            }
            if (event.type === "message_stop" || (event.type === "message" && stopReason)) {
                completed = true;
            }
            if (text) {
                utils.onDelta(text);
            }
        },
    );
    if (!completed) {
        throw new Error("SCRIPT_TEXT_INCOMPLETE");
    }
    return text;
}`,(()=>{async function t(e){if(e.tools)return e.utils.runTextAgent("anthropic",{maxOutputTokens:16384,providerOptions:e.reasoningEffort==="auto"?void 0:{anthropic:{thinking:{type:"adaptive"},effort:e.reasoningEffort}}});const{model:r,messages:a,apiKey:s,utils:o}=e,n=a.filter(c=>c.role==="system").flatMap(c=>typeof c.content=="string"?[{type:"text",text:c.content}]:c.content),p=await Promise.all(a.filter(c=>c.role!=="system").map(async({role:c,content:u})=>({role:c,content:typeof u=="string"?u:await Promise.all(u.map(async h=>{if(h.type==="text")return h;const f=h.image_url.url;if(f.startsWith("https:")||f.startsWith("http:"))return{type:"image",source:{type:"url",url:f}};const b=await o.toDataUrl(f),[E,P]=b.split(",");return{type:"image",source:{type:"base64",media_type:E.slice(5,E.indexOf(";")),data:P}}}))})));let i="",m=!1;if(await o.stream({url:o.http.url("/messages"),headers:{"x-api-key":s,"anthropic-version":"2023-06-01","anthropic-dangerous-direct-browser-access":"true"},data:{model:r,messages:p,...n.length?{system:n}:{},max_tokens:16384,stream:!0}},c=>{if(c.type==="error"||c.error)throw new Error("text request failed");const u=c.type==="message_delta"?c.delta.stop_reason:c.stop_reason;if(u==="max_tokens"||u==="model_context_window_exceeded")throw new Error("SCRIPT_TEXT_INCOMPLETE");if(u&&u!=="end_turn"&&u!=="stop_sequence")throw new Error("text request failed");c.type==="content_block_start"&&c.content_block.type==="text"&&(i+=c.content_block.text),c.type==="content_block_delta"&&c.delta.type==="text_delta"&&(i+=c.delta.text),c.type==="message"&&(i=c.content.filter(h=>h.type==="text").map(h=>h.text).join("")),(c.type==="message_stop"||c.type==="message"&&u)&&(m=!0),i&&o.onDelta(i)}),!m)throw new Error("SCRIPT_TEXT_INCOMPLETE");return i}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string|undefined} params.options.size 图片像素尺寸，如 1024x1024；自动时未设置
 * @param {string|undefined} params.options.ratio 原始图片比例，如 16:9 或 1024:768；协议支持的比例由脚本转换
 * @param {string|undefined} params.options.resolution 图片预设分辨率档位，如 1K、2K、4K；自定义尺寸未设置，由脚本按需推导
 * @param {string|undefined} params.options.quality 图片质量
 * @param {number} params.options.count 生成图片数量
 * @param {string|undefined} params.options.background transparent 表示透明背景
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Array<string|{url:string}|{b64_json:string}>>} 图片 URL / data URL 数组，或包含 url / b64_json 的对象数组
 */
async function main(params) {
    const { model, prompt, images, baseUrl, apiKey, options, utils } = params;
    const root = baseUrl.replace(/\\/+$/, "").replace(/\\/v1(?:beta)?$/, "") + "/v1beta";
    const parts = [
        { text: prompt },
        ...(await Promise.all(
            images.map(async (image) => {
                const [header, data] = (await utils.toDataUrl(image)).split(",");
                return {
                    inlineData: {
                        mimeType: header.slice(5, -7),
                        data,
                    },
                };
            }),
        )),
    ];
    const { count, ratio, resolution, size } = options;
    const supportedRatios = ["1:1", "1:4", "1:8", "2:3", "3:2", "3:4", "4:1", "4:3", "4:5", "5:4", "8:1", "9:16", "16:9", "21:9"];
    let aspectRatio;
    if (ratio) {
        const [width, height] = ratio.split(":").map(Number);
        const target = width / height;
        aspectRatio = supportedRatios.reduce((best, item) => {
            const [currentWidth, currentHeight] = item.split(":").map(Number);
            const [bestWidth, bestHeight] = best.split(":").map(Number);
            return Math.abs(currentWidth / currentHeight - target) < Math.abs(bestWidth / bestHeight - target) ? item : best;
        });
    }
    let imageSize = resolution;
    if (!imageSize && size) {
        const edge = Math.max(...size.split("x").map(Number));
        imageSize = edge <= 768 ? "512" : edge <= 1536 ? "1K" : edge <= 3072 ? "2K" : "4K";
    }
    const results = await Promise.all(
        Array.from({ length: count }, async () => {
            const data = await utils.request({
                method: "post",
                url:
                    root +
                    "/models/" +
                    encodeURIComponent(model.replace(/^models\\//, "")) +
                    ":generateContent",
                headers: { "x-goog-api-key": apiKey },
                timeout: 600000,
                data: {
                    contents: [
                        {
                            role: "user",
                            parts,
                        },
                    ],
                    generationConfig: {
                        responseModalities: ["TEXT", "IMAGE"],
                        imageConfig: {
                            ...(aspectRatio ? { aspectRatio } : {}),
                            ...(imageSize ? { imageSize: imageSize.toUpperCase() } : {}),
                        },
                    },
                },
            });
            if (data.error || data.promptFeedback?.blockReason) {
                throw new Error(data.error?.message || data.error || data.promptFeedback?.blockReasonMessage || data.promptFeedback?.blockReason || "image request failed");
            }
            const candidates = data.candidates || [];
            const images = candidates
                .flatMap((candidate) => candidate.content?.parts || [])
                .flatMap((part) => {
                    const inline = part.inlineData || part.inline_data;
                    if (inline) {
                        return [
                            "data:" +
                                (inline.mimeType || inline.mime_type) +
                                ";base64," +
                                inline.data,
                        ];
                    }
                    return part.fileData?.fileUri ? [part.fileData.fileUri] : [];
                });
            if (!images.length) {
                const detail = candidates.map((candidate) => candidate.finishMessage || candidate.finishReason).filter(Boolean).join("; ");
                throw new Error(detail || "模型未返回图片，请检查模型是否支持生图。");
            }
            return images;
        }),
    );
    return results.flat();
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,baseUrl:o,apiKey:n,options:p,utils:i}=e,m=o.replace(/\/+$/,"").replace(/\/v1(?:beta)?$/,"")+"/v1beta",c=[{text:a},...await Promise.all(s.map(async g=>{const[d,w]=(await i.toDataUrl(g)).split(",");return{inlineData:{mimeType:d.slice(5,-7),data:w}}}))],{count:u,ratio:h,resolution:f,size:b}=p,E=["1:1","1:4","1:8","2:3","3:2","3:4","4:1","4:3","4:5","5:4","8:1","9:16","16:9","21:9"];let P;if(h){const[g,d]=h.split(":").map(Number),w=g/d;P=E.reduce((y,v)=>{const[S,x]=v.split(":").map(Number),[j,T]=y.split(":").map(Number);return Math.abs(S/x-w)<Math.abs(j/T-w)?v:y})}let U=f;if(!U&&b){const g=Math.max(...b.split("x").map(Number));U=g<=768?"512":g<=1536?"1K":g<=3072?"2K":"4K"}return(await Promise.all(Array.from({length:u},async()=>{const g=await i.request({method:"post",url:m+"/models/"+encodeURIComponent(r.replace(/^models\//,""))+":generateContent",headers:{"x-goog-api-key":n},timeout:6e5,data:{contents:[{role:"user",parts:c}],generationConfig:{responseModalities:["TEXT","IMAGE"],imageConfig:{...P?{aspectRatio:P}:{},...U?{imageSize:U.toUpperCase()}:{}}}}});if(g.error||g.promptFeedback?.blockReason)throw new Error(g.error?.message||g.error||g.promptFeedback?.blockReasonMessage||g.promptFeedback?.blockReason||"image request failed");const d=g.candidates||[],w=d.flatMap(y=>y.content?.parts||[]).flatMap(y=>{const v=y.inlineData||y.inline_data;return v?["data:"+(v.mimeType||v.mime_type)+";base64,"+v.data]:y.fileData?.fileUri?[y.fileData.fileUri]:[]});if(!w.length){const y=d.map(v=>v.finishMessage||v.finishReason).filter(Boolean).join("; ");throw new Error(y||"模型未返回图片，请检查模型是否支持生图。")}return w}))).flat()}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {object|undefined} params.tools 聊天使用的画布工具；存在时 messages 使用 AI SDK ModelMessage 格式
 * @param {function(string, object=):Promise<object>} params.utils.runTextAgent 使用 responses / chat-completions / anthropic / gemini 协议返回 {text,messages}，保留工具调用上下文；第二个参数提供协议专属 providerOptions 和 maxOutputTokens
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<string|{text:string,messages:Array<object>}>} 普通文本返回字符串；工具模式返回 runTextAgent 结果
 */
async function main(params) {
    if (params.tools) {
        if (params.reasoningEffort === "xhigh") {
            throw new Error("TEXT_REASONING_UNSUPPORTED");
        }
        return params.utils.runTextAgent("gemini", {
            providerOptions: params.reasoningEffort === "auto" ? undefined : {
                google: { thinkingConfig: { thinkingLevel: params.reasoningEffort } },
            },
        });
    }

    const { model, messages, baseUrl, apiKey, utils } = params;
    const root = baseUrl.replace(/\\/+$/, "").replace(/\\/v1(?:beta)?$/, "") + "/v1beta";
    const systems = messages
        .filter((message) => message.role === "system")
        .map((message) => message.content)
        .join("\\n\\n");
    const contents = messages
        .filter((message) => message.role !== "system")
        .map(({ role, content }) => ({
            role: role === "assistant" ? "model" : "user",
            parts:
                typeof content === "string"
                    ? [{ text: content }]
                    : content.map((part) => {
                          if (part.type === "text") {
                              return { text: part.text };
                          }
                          const url = part.image_url.url;
                          if (!url.startsWith("data:")) {
                              return {
                                  fileData: {
                                      fileUri: url,
                                      mimeType: "image/png",
                                  },
                              };
                          }
                          const [header, data] = url.split(",");
                          return {
                              inlineData: {
                                  mimeType: header.slice(5, -7),
                                  data,
                              },
                          };
                      }),
        }));
    let text = "";
    await utils.stream(
        {
            url:
                root +
                "/models/" +
                encodeURIComponent(model.replace(/^models\\//, "")) +
                ":streamGenerateContent?alt=sse",
            headers: { "x-goog-api-key": apiKey },
            data: {
                contents,
                ...(systems ? { systemInstruction: { parts: [{ text: systems }] } } : {}),
            },
        },
        (event) => {
            if (event.error || event.promptFeedback?.blockReason) {
                throw new Error("text request failed");
            }
            for (const candidate of event.candidates || []) {
                for (const part of candidate.content?.parts || []) {
                    if (part.text && !part.thought) {
                        text += part.text;
                    }
                }
            }
            if (text) {
                utils.onDelta(text);
            }
        },
    );
    return text;
}`,(()=>{async function t(e){if(e.tools){if(e.reasoningEffort==="xhigh")throw new Error("TEXT_REASONING_UNSUPPORTED");return e.utils.runTextAgent("gemini",{providerOptions:e.reasoningEffort==="auto"?void 0:{google:{thinkingConfig:{thinkingLevel:e.reasoningEffort}}}})}const{model:r,messages:a,baseUrl:s,apiKey:o,utils:n}=e,p=s.replace(/\/+$/,"").replace(/\/v1(?:beta)?$/,"")+"/v1beta",i=a.filter(u=>u.role==="system").map(u=>u.content).join(`

`),m=a.filter(u=>u.role!=="system").map(({role:u,content:h})=>({role:u==="assistant"?"model":"user",parts:typeof h=="string"?[{text:h}]:h.map(f=>{if(f.type==="text")return{text:f.text};const b=f.image_url.url;if(!b.startsWith("data:"))return{fileData:{fileUri:b,mimeType:"image/png"}};const[E,P]=b.split(",");return{inlineData:{mimeType:E.slice(5,-7),data:P}}})}));let c="";return await n.stream({url:p+"/models/"+encodeURIComponent(r.replace(/^models\//,""))+":streamGenerateContent?alt=sse",headers:{"x-goog-api-key":o},data:{contents:m,...i?{systemInstruction:{parts:[{text:i}]}}:{}}},u=>{if(u.error||u.promptFeedback?.blockReason)throw new Error("text request failed");for(const h of u.candidates||[])for(const f of h.content?.parts||[])f.text&&!f.thought&&(c+=f.text);c&&n.onDelta(c)}),c}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const { model, prompt, images, videos, audios, baseUrl, apiKey, taskId, options, utils } =
        params;
    const root = baseUrl.replace(/\\/+$/, "").replace(/\\/v1(?:beta)?$/, "") + "/v1beta";
    const headers = { "x-goog-api-key": apiKey };
    function unwrap(payload) {
        if (payload.code !== undefined && payload.code !== 0 && payload.code !== "0") {
            throw new Error("video request failed");
        }
        return payload.code !== undefined ? payload.data : payload;
    }
    if (taskId) {
        const state = unwrap(
            await utils.request({
                method: "get",
                url: root + "/" + taskId,
                headers,
            }),
        );
        if (state.error) {
            return { status: "failed" };
        }
        if (!state.done) {
            return { status: "pending" };
        }
        const uri = state.response.generateVideoResponse.generatedSamples[0].video.uri;
        return {
            status: "completed",
            result: await utils.request({
                method: "get",
                url: uri,
                headers,
                responseType: "blob",
            }),
        };
    }
    async function inline(source) {
        const dataUrl = await utils.toDataUrl(source);
        const [header, data] = dataUrl.split(",");
        return {
            bytesBase64Encoded: data,
            mimeType: header.slice(5, -7),
        };
    }
    const { mode, ratio, seconds, resolution } = options;
    const instance = { prompt };
    if (mode === "frames") {
        if (images[0]) {
            instance.image = await inline(images[0]);
        }
        if (images[1]) {
            instance.lastFrame = await inline(images[1]);
        }
    } else {
        instance.referenceImages = await Promise.all(
            images.map(async (image) => ({
                image: await inline(image),
                referenceType: "asset",
            })),
        );
    }
    if (videos[0]) {
        instance.video = await inline(videos[0]);
    }
    if (audios[0]) {
        instance.audio = await inline(audios[0]);
    }
    const created = unwrap(
        await utils.request({
            method: "post",
            url:
                root +
                "/models/" +
                encodeURIComponent(model.replace(/^models\\//, "")) +
                ":predictLongRunning",
            headers,
            data: {
                instances: [instance],
                parameters: {
                    aspectRatio: ratio,
                    durationSeconds: Number(seconds),
                    resolution,
                },
            },
        }),
    );
    if (created.error) {
        throw new Error("video request failed");
    }
    return { id: created.name };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,baseUrl:p,apiKey:i,taskId:m,options:c,utils:u}=e,h=p.replace(/\/+$/,"").replace(/\/v1(?:beta)?$/,"")+"/v1beta",f={"x-goog-api-key":i};function b(y){if(y.code!==void 0&&y.code!==0&&y.code!=="0")throw new Error("video request failed");return y.code!==void 0?y.data:y}if(m){const y=b(await u.request({method:"get",url:h+"/"+m,headers:f}));if(y.error)return{status:"failed"};if(!y.done)return{status:"pending"};const v=y.response.generateVideoResponse.generatedSamples[0].video.uri;return{status:"completed",result:await u.request({method:"get",url:v,headers:f,responseType:"blob"})}}async function E(y){const v=await u.toDataUrl(y),[S,x]=v.split(",");return{bytesBase64Encoded:x,mimeType:S.slice(5,-7)}}const{mode:P,ratio:U,seconds:R,resolution:g}=c,d={prompt:a};P==="frames"?(s[0]&&(d.image=await E(s[0])),s[1]&&(d.lastFrame=await E(s[1]))):d.referenceImages=await Promise.all(s.map(async y=>({image:await E(y),referenceType:"asset"}))),o[0]&&(d.video=await E(o[0])),n[0]&&(d.audio=await E(n[0]));const w=b(await u.request({method:"post",url:h+"/models/"+encodeURIComponent(r.replace(/^models\//,""))+":predictLongRunning",headers:f,data:{instances:[d],parameters:{aspectRatio:U,durationSeconds:Number(R),resolution:g}}}));if(w.error)throw new Error("video request failed");return{id:w.name}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string|undefined} params.options.size 图片像素尺寸，如 1024x1024；自动时未设置
 * @param {string|undefined} params.options.ratio 原始图片比例，如 16:9 或 1024:768；协议支持的比例由脚本转换
 * @param {string|undefined} params.options.resolution 图片预设分辨率档位，如 1K、2K、4K；自定义尺寸未设置，由脚本按需推导
 * @param {string|undefined} params.options.quality 图片质量
 * @param {number} params.options.count 生成图片数量
 * @param {string|undefined} params.options.background transparent 表示透明背景
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Array<string|{url:string}|{b64_json:string}>>} 图片 URL / data URL 数组，或包含 url / b64_json 的对象数组
 */
async function main(params) {
    const { model, prompt, images, options, utils } = params;
    if (!options.size) {
        throw new Error("SCRIPT_IMAGE_SIZE_REQUIRED");
    }
    const body = {
        model,
        prompt,
        size: ["1K", "2K", "3K", "4K"].includes(options.resolution)
            ? options.resolution
            : options.size,
        ...(options.ratio ? { ratio: options.ratio } : {}),
        ...(images.length
            ? {
                  extra_body: {
                      image: await Promise.all(
                          images.map((image) =>
                              image.startsWith("blob:") ? utils.toDataUrl(image) : image,
                          ),
                      ),
                      response_format: "b64_json",
                  },
              }
            : { return_base64: true }),
    };
    const results = await Promise.all(
        Array.from({ length: options.count }, async () => {
            const result = await utils.http.post("/images/generations", body);
            if (result.error) {
                throw new Error("image request failed");
            }
            return result.data;
        }),
    );
    return results.flat();
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,options:o,utils:n}=e;if(!o.size)throw new Error("SCRIPT_IMAGE_SIZE_REQUIRED");const p={model:r,prompt:a,size:["1K","2K","3K","4K"].includes(o.resolution)?o.resolution:o.size,...o.ratio?{ratio:o.ratio}:{},...s.length?{extra_body:{image:await Promise.all(s.map(m=>m.startsWith("blob:")?n.toDataUrl(m):m)),response_format:"b64_json"}}:{return_base64:!0}};return(await Promise.all(Array.from({length:o.count},async()=>{const m=await n.http.post("/images/generations",p);if(m.error)throw new Error("image request failed");return m.data}))).flat()}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {object|undefined} params.tools 聊天使用的画布工具；存在时 messages 使用 AI SDK ModelMessage 格式
 * @param {function(string, object=):Promise<object>} params.utils.runTextAgent 使用 responses / chat-completions / anthropic / gemini 协议返回 {text,messages}，保留工具调用上下文；第二个参数提供协议专属 providerOptions 和 maxOutputTokens
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<string|{text:string,messages:Array<object>}>} 普通文本返回字符串；工具模式返回 runTextAgent 结果
 */
async function main(params) {
    if (params.tools) {
        return params.utils.runTextAgent("chat-completions", {
            providerOptions: {
                openai: {
                    store: false,
                    ...(params.reasoningEffort !== "auto" ? { reasoningEffort: params.reasoningEffort } : {}),
                },
            },
        });
    }
    const { model, messages, baseUrl, apiKey, utils } = params;
    const root = baseUrl.replace(/\\/+$/, "").replace(/\\/v1$/, "");
    let text = "";
    await utils.stream(
        {
            url: root + "/v1/chat/completions",
            headers: { Authorization: "Bearer " + apiKey },
            data: {
                model,
                messages,
                stream: true,
            },
        },
        (event) => {
            if (event.error) {
                throw new Error("text request failed");
            }
            const choice = event.choices?.[0];
            if (choice?.delta?.content) {
                text += choice.delta.content;
            }
            if (choice?.message?.content) {
                text = choice.message.content;
            }
            if (text) {
                utils.onDelta(text);
            }
        },
    );
    return text;
}`,(()=>{async function t(e){if(e.tools)return e.utils.runTextAgent("chat-completions",{providerOptions:{openai:{store:!1,...e.reasoningEffort!=="auto"?{reasoningEffort:e.reasoningEffort}:{}}}});const{model:r,messages:a,baseUrl:s,apiKey:o,utils:n}=e,p=s.replace(/\/+$/,"").replace(/\/v1$/,"");let i="";return await n.stream({url:p+"/v1/chat/completions",headers:{Authorization:"Bearer "+o},data:{model:r,messages:a,stream:!0}},m=>{if(m.error)throw new Error("text request failed");const c=m.choices?.[0];c?.delta?.content&&(i+=c.delta.content),c?.message?.content&&(i=c.message.content),i&&n.onDelta(i)}),i}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const { model, prompt, images: sourceImages, videos: sourceVideos, audios: sourceAudios, baseUrl, apiKey, taskId, options, utils } =
        params;
    if (taskId) {
        const root = baseUrl.replace(/\\/+$/, "").replace(/\\/v1$/, "");
        const state = await utils.request({
            method: "get",
            url: root + "/agnesapi",
            headers: { Authorization: "Bearer " + apiKey },
            params: {
                video_id: taskId,
                model_name: model,
            },
        });
        if (state.status === "completed") {
            return {
                status: "completed",
                result: { url: state.url },
            };
        }
        if (state.status === "failed") {
            return { status: "failed" };
        }
        if (state.status === "queued" || state.status === "in_progress") {
            return { status: "pending" };
        }
        throw new Error("video status unavailable");
    }
    const images = [];
    const videos = [];
    const audios = [];
    for (const [sources, destination] of [[sourceImages, images], [sourceVideos, videos], [sourceAudios, audios]]) {
        for (const source of sources) {
            destination.push(await utils.toPublicUrl(source));
        }
    }
    const mode =
        !images.length && !videos.length && !audios.length
            ? "text"
            : videos.length || audios.length || options.mode === "reference"
              ? "reference"
              : "keyframe";
    const body = {
        model,
        prompt,
        mode,
        seconds: String(options.seconds),
        size: options.resolution.toUpperCase(),
        aspect_ratio: options.ratio,
    };
    if (mode === "keyframe") {
        body.first_frame = images[0];
        if (images[1]) {
            body.last_frame = images[1];
        }
    }
    if (mode === "reference") {
        body.images = images;
        body.videos = videos.map((url) => ({ url }));
        body.audios = audios;
    }
    const created = await utils.http.post("/videos", body);
    return { id: created.video_id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,baseUrl:p,apiKey:i,taskId:m,options:c,utils:u}=e;if(m){const R=p.replace(/\/+$/,"").replace(/\/v1$/,""),g=await u.request({method:"get",url:R+"/agnesapi",headers:{Authorization:"Bearer "+i},params:{video_id:m,model_name:r}});if(g.status==="completed")return{status:"completed",result:{url:g.url}};if(g.status==="failed")return{status:"failed"};if(g.status==="queued"||g.status==="in_progress")return{status:"pending"};throw new Error("video status unavailable")}const h=[],f=[],b=[];for(const[R,g]of[[s,h],[o,f],[n,b]])for(const d of R)g.push(await u.toPublicUrl(d));const E=!h.length&&!f.length&&!b.length?"text":f.length||b.length||c.mode==="reference"?"reference":"keyframe",P={model:r,prompt:a,mode:E,seconds:String(c.seconds),size:c.resolution.toUpperCase(),aspect_ratio:c.ratio};return E==="keyframe"&&(P.first_frame=h[0],h[1]&&(P.last_frame=h[1])),E==="reference"&&(P.images=h,P.videos=f.map(R=>({url:R})),P.audios=b),{id:(await u.http.post("/videos",P)).video_id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        baseUrl,
        apiKey,
        utils,
    } = params;
    // 渠道可填写服务根地址或下方完整路径；保留部署时的子目录。
    const path = "/api/v3";
    const base = baseUrl.replace(/\\/$/, "");
    const root = base.endsWith(path) ? base : base.replace(/\\/v1$/, "") + path;
    const headers = {
        Authorization: "Bearer " + apiKey,
    };
    if (taskId) {
        const endpoint = root + "/contents/generations/tasks";
        const state = await utils.request({
            method: "get",
            url: endpoint + "/" + encodeURIComponent(taskId),
            headers,
        });
        if (state.status === "succeeded" && state.content?.video_url) {
            return {
                status: "completed",
                result: { url: state.content.video_url },
            };
        }
        if (["queued", "running"].includes(state.status)) {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    const endpoint = root + "/contents/generations/tasks";
    const referenceMode = options.mode === "reference" || videos.length > 0 || audios.length > 0;
    const content = [{
        type: "text",
        text: prompt,
    }];
    for (const [index, image] of images.entries()) {
        content.push({
            type: "image_url",
            image_url: {
                url: image.startsWith("asset:") ? image
                    : /^https?:/.test(image) ? await utils.toPublicUrl(image) : await utils.toDataUrl(image),
            },
            role: referenceMode ? "reference_image" : index === 0 ? "first_frame" : "last_frame",
        });
    }
    for (const video of videos) {
        content.push({
            type: "video_url",
            video_url: {
                url: video.startsWith("asset:") ? video : await utils.toPublicUrl(video),
            },
            role: "reference_video",
        });
    }
    for (const audio of audios) {
        content.push({
            type: "audio_url",
            audio_url: {
                url: audio.startsWith("asset:") ? audio
                    : /^https?:/.test(audio) ? await utils.toPublicUrl(audio) : await utils.toDataUrl(audio),
            },
            role: "reference_audio",
        });
    }
    const created = await utils.request({
        method: "post",
        url: endpoint,
        headers,
        data: {
            model,
            content,
            duration: Number(options.seconds),
            resolution: options.resolution,
            ratio: images.length && !referenceMode ? "adaptive" : options.ratio,
            generate_audio: options.generateAudio,
            watermark: options.watermark,
        },
    });
    return { id: created.id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,baseUrl:m,apiKey:c,utils:u}=e,h="/api/v3",f=m.replace(/\/$/,""),b=f.endsWith(h)?f:f.replace(/\/v1$/,"")+h,E={Authorization:"Bearer "+c};if(p){const d=b+"/contents/generations/tasks",w=await u.request({method:"get",url:d+"/"+encodeURIComponent(p),headers:E});return w.status==="succeeded"&&w.content?.video_url?{status:"completed",result:{url:w.content.video_url}}:["queued","running"].includes(w.status)?{status:"pending"}:{status:"failed"}}const P=b+"/contents/generations/tasks",U=i.mode==="reference"||o.length>0||n.length>0,R=[{type:"text",text:a}];for(const[d,w]of s.entries())R.push({type:"image_url",image_url:{url:w.startsWith("asset:")?w:/^https?:/.test(w)?await u.toPublicUrl(w):await u.toDataUrl(w)},role:U?"reference_image":d===0?"first_frame":"last_frame"});for(const d of o)R.push({type:"video_url",video_url:{url:d.startsWith("asset:")?d:await u.toPublicUrl(d)},role:"reference_video"});for(const d of n)R.push({type:"audio_url",audio_url:{url:d.startsWith("asset:")?d:/^https?:/.test(d)?await u.toPublicUrl(d):await u.toDataUrl(d)},role:"reference_audio"});return{id:(await u.request({method:"post",url:P,headers:E,data:{model:r,content:R,duration:Number(i.seconds),resolution:i.resolution,ratio:s.length&&!U?"adaptive":i.ratio,generate_audio:i.generateAudio,watermark:i.watermark}})).id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        baseUrl,
        apiKey,
        utils,
    } = params;
    // 渠道可填写服务根地址或下方完整路径；保留部署时的子目录。
    const path = "/api/v1";
    const base = baseUrl.replace(/\\/$/, "");
    const root = base.endsWith(path) ? base : base.replace(/\\/v1$/, "") + path;
    const headers = {
        Authorization: "Bearer " + apiKey,
    };
    if (taskId) {
        const state = await utils.request({
            method: "get",
            url: root + "/tasks/" + encodeURIComponent(taskId),
            headers,
        });
        if (state.output?.task_status === "SUCCEEDED") {
            return {
                status: "completed",
                result: { url: state.output.video_url },
            };
        }
        if (["PENDING", "RUNNING"].includes(state.output?.task_status)) {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    const frames = model.includes("-kf2v");
    const speech = model.includes("-s2v");
    const media = model.startsWith("wan3.") || /^wan2\\.7-(i2v|r2v)(-|$)/.test(model);
    const service = frames || speech ? "image2video" : "video-generation";
    const input = { prompt };
    const parameters = {
        resolution: options.resolution.toUpperCase(),
    };
    if (frames) {
        if (!images.length) {
            throw new Error("SCRIPT_IMAGE_REQUIRED");
        }
        if (images.length > 2 || videos.length || audios.length) {
            throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
        }
        input.first_frame_url = await utils.toPublicUrl(images[0]);
        if (images[1]) {
            input.last_frame_url = await utils.toPublicUrl(images[1]);
        }
        parameters.duration = Number(options.seconds);
    } else if (speech) {
        if (images.length !== 1 || audios.length !== 1 || videos.length) {
            throw new Error("SCRIPT_IMAGE_AUDIO_REQUIRED");
        }
        input.image_url = await utils.toPublicUrl(images[0]);
        input.audio_url = await utils.toPublicUrl(audios[0]);
    } else if (media) {
        input.media = [];
        const referenceMode = model.includes("-r2v") || options.mode === "reference" ||
            (!model.includes("2.7-i2v") && (videos.length > 0 || audios.length > 0));
        for (const [index, image] of images.entries()) {
            input.media.push({
                type: referenceMode ? "reference_image" : index === 0 ? "first_frame" : "last_frame",
                url: await utils.toPublicUrl(image),
            });
        }
        for (const video of videos) {
            input.media.push({
                type: model.includes("2.7-i2v") ? "first_clip" : "reference_video",
                url: await utils.toPublicUrl(video),
            });
        }
        for (const audio of audios) {
            input.media.push({
                type: model.includes("2.7-i2v") ? "driving_audio" : "reference_audio",
                url: await utils.toPublicUrl(audio),
            });
        }
        if (!input.media.length) {
            delete input.media;
        }
        parameters.ratio = options.ratio;
        parameters.duration = Number(options.seconds);
        parameters.watermark = options.watermark;
        parameters.audio = options.generateAudio;
    } else {
        if (videos.length || images.length > 1 || audios.length > 1) {
            throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
        }
        if (images.length) {
            input.img_url = await utils.toPublicUrl(images[0]);
        } else if (model.startsWith("wan2.7-t2v")) {
            parameters.ratio = options.ratio;
        } else {
            if (!options.size) {
                throw new Error("SCRIPT_IMAGE_SIZE_REQUIRED");
            }
            parameters.size = options.size.replace("x", "*");
            delete parameters.resolution;
        }
        if (audios.length) {
            input.audio_url = await utils.toPublicUrl(audios[0]);
        }
        parameters.duration = Number(options.seconds);
    }
    const created = await utils.request({
        method: "post",
        url: root + "/services/aigc/" + service + "/video-synthesis",
        headers: {
            ...headers,
            "X-DashScope-Async": "enable",
        },
        data: {
            model,
            input,
            parameters,
        },
    });
    return { id: created.output?.task_id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,baseUrl:m,apiKey:c,utils:u}=e,h="/api/v1",f=m.replace(/\/$/,""),b=f.endsWith(h)?f:f.replace(/\/v1$/,"")+h,E={Authorization:"Bearer "+c};if(p){const v=await u.request({method:"get",url:b+"/tasks/"+encodeURIComponent(p),headers:E});return v.output?.task_status==="SUCCEEDED"?{status:"completed",result:{url:v.output.video_url}}:["PENDING","RUNNING"].includes(v.output?.task_status)?{status:"pending"}:{status:"failed"}}const P=r.includes("-kf2v"),U=r.includes("-s2v"),R=r.startsWith("wan3.")||/^wan2\.7-(i2v|r2v)(-|$)/.test(r),g=P||U?"image2video":"video-generation",d={prompt:a},w={resolution:i.resolution.toUpperCase()};if(P){if(!s.length)throw new Error("SCRIPT_IMAGE_REQUIRED");if(s.length>2||o.length||n.length)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");d.first_frame_url=await u.toPublicUrl(s[0]),s[1]&&(d.last_frame_url=await u.toPublicUrl(s[1])),w.duration=Number(i.seconds)}else if(U){if(s.length!==1||n.length!==1||o.length)throw new Error("SCRIPT_IMAGE_AUDIO_REQUIRED");d.image_url=await u.toPublicUrl(s[0]),d.audio_url=await u.toPublicUrl(n[0])}else if(R){d.media=[];const v=r.includes("-r2v")||i.mode==="reference"||!r.includes("2.7-i2v")&&(o.length>0||n.length>0);for(const[S,x]of s.entries())d.media.push({type:v?"reference_image":S===0?"first_frame":"last_frame",url:await u.toPublicUrl(x)});for(const S of o)d.media.push({type:r.includes("2.7-i2v")?"first_clip":"reference_video",url:await u.toPublicUrl(S)});for(const S of n)d.media.push({type:r.includes("2.7-i2v")?"driving_audio":"reference_audio",url:await u.toPublicUrl(S)});d.media.length||delete d.media,w.ratio=i.ratio,w.duration=Number(i.seconds),w.watermark=i.watermark,w.audio=i.generateAudio}else{if(o.length||s.length>1||n.length>1)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");if(s.length)d.img_url=await u.toPublicUrl(s[0]);else if(r.startsWith("wan2.7-t2v"))w.ratio=i.ratio;else{if(!i.size)throw new Error("SCRIPT_IMAGE_SIZE_REQUIRED");w.size=i.size.replace("x","*"),delete w.resolution}n.length&&(d.audio_url=await u.toPublicUrl(n[0])),w.duration=Number(i.seconds)}return{id:(await u.request({method:"post",url:b+"/services/aigc/"+g+"/video-synthesis",headers:{...E,"X-DashScope-Async":"enable"},data:{model:r,input:d,parameters:w}})).output?.task_id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        baseUrl,
        apiKey,
        utils,
    } = params;
    // 渠道可填写服务根地址或下方完整路径；保留部署时的子目录。
    const path = "/v1/videos";
    const base = baseUrl.replace(/\\/$/, "");
    const root = base.endsWith(path) ? base : base.replace(/\\/v1$/, "") + path;
    const headers = {
        Authorization: "Bearer " + apiKey,
    };
    if (taskId) {
        const state = await utils.request({
            method: "get",
            url: root + "/" + taskId,
            headers,
        });
        if (state.code !== 0) {
            return { status: "failed" };
        }
        if (state.data.task_status === "succeed") {
            return {
                status: "completed",
                result: { url: state.data.task_result.videos[0].url },
            };
        }
        if (["submitted", "processing"].includes(state.data.task_status)) {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    const operation = images.length ? "image2video" : "text2video";
    if (videos.length || audios.length) {
        throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
    }
    const data = {
        model_name: model,
        prompt,
        duration: options.seconds,
        aspect_ratio: options.ratio,
    };
    if (images.length) {
        if (images.length > 2 || options.mode === "reference") {
            throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
        }
        data.image = await utils.toPublicUrl(images[0]);
        if (images[1]) {
            data.image_tail = await utils.toPublicUrl(images[1]);
        }
    }
    const created = await utils.request({
        method: "post",
        url: root + "/" + operation,
        headers,
        data,
    });
    if (created.code !== 0) {
        throw new Error("video creation failed");
    }
    // 将创建类型一并保存，查询时不依赖图片或当前生成设置。
    return { id: operation + "/" + encodeURIComponent(created.data.task_id) };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,baseUrl:m,apiKey:c,utils:u}=e,h="/v1/videos",f=m.replace(/\/$/,""),b=f.endsWith(h)?f:f.replace(/\/v1$/,"")+h,E={Authorization:"Bearer "+c};if(p){const g=await u.request({method:"get",url:b+"/"+p,headers:E});return g.code!==0?{status:"failed"}:g.data.task_status==="succeed"?{status:"completed",result:{url:g.data.task_result.videos[0].url}}:["submitted","processing"].includes(g.data.task_status)?{status:"pending"}:{status:"failed"}}const P=s.length?"image2video":"text2video";if(o.length||n.length)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");const U={model_name:r,prompt:a,duration:i.seconds,aspect_ratio:i.ratio};if(s.length){if(s.length>2||i.mode==="reference")throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");U.image=await u.toPublicUrl(s[0]),s[1]&&(U.image_tail=await u.toPublicUrl(s[1]))}const R=await u.request({method:"post",url:b+"/"+P,headers:E,data:U});if(R.code!==0)throw new Error("video creation failed");return{id:P+"/"+encodeURIComponent(R.data.task_id)}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        baseUrl,
        apiKey,
        utils,
    } = params;
    // 渠道可填写服务根地址或下方完整路径；保留部署时的子目录。
    const path = "/ent/v2";
    const base = baseUrl.replace(/\\/$/, "");
    const root = base.endsWith(path) ? base : base.replace(/\\/v1$/, "") + path;
    const headers = {
        Authorization: "Token " + apiKey,
    };
    if (taskId) {
        const state = await utils.request({
            method: "get",
            url: root + "/tasks/" + encodeURIComponent(taskId) + "/creations",
            headers,
        });
        if (state.state === "success") {
            return {
                status: "completed",
                result: { url: state.creations[0].url },
            };
        }
        if (["created", "queueing", "processing"].includes(state.state)) {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    if (videos.length || audios.length) {
        throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
    }
    const operation = !images.length
        ? "text2video"
        : options.mode === "reference"
            ? "reference2video"
            : images.length === 1 ? "img2video" : "start-end2video";
    const data = {
        model,
        prompt,
        duration: Number(options.seconds),
        resolution: options.resolution,
    };
    if (images.length) {
        data.images = [];
        for (const image of images) {
            data.images.push(await utils.toPublicUrl(image));
        }
    } else {
        data.aspect_ratio = options.ratio;
    }
    const created = await utils.request({
        method: "post",
        url: root + "/" + operation,
        headers,
        data,
    });
    return { id: created.task_id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,baseUrl:m,apiKey:c,utils:u}=e,h="/ent/v2",f=m.replace(/\/$/,""),b=f.endsWith(h)?f:f.replace(/\/v1$/,"")+h,E={Authorization:"Token "+c};if(p){const g=await u.request({method:"get",url:b+"/tasks/"+encodeURIComponent(p)+"/creations",headers:E});return g.state==="success"?{status:"completed",result:{url:g.creations[0].url}}:["created","queueing","processing"].includes(g.state)?{status:"pending"}:{status:"failed"}}if(o.length||n.length)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");const P=s.length?i.mode==="reference"?"reference2video":s.length===1?"img2video":"start-end2video":"text2video",U={model:r,prompt:a,duration:Number(i.seconds),resolution:i.resolution};if(s.length){U.images=[];for(const g of s)U.images.push(await u.toPublicUrl(g))}else U.aspect_ratio=i.ratio;return{id:(await u.request({method:"post",url:b+"/"+P,headers:E,data:U})).task_id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        baseUrl,
        apiKey,
        utils,
    } = params;
    // 渠道可填写服务根地址或下方完整路径；保留部署时的子目录。
    const path = "/v1";
    const base = baseUrl.replace(/\\/$/, "");
    const root = base.endsWith(path) ? base : base.replace(/\\/v1$/, "") + path;
    const headers = {
        Authorization: "Bearer " + apiKey,
    };
    if (taskId) {
        const state = await utils.request({
            method: "get",
            url: root + "/query/video_generation?task_id=" + encodeURIComponent(taskId),
            headers,
        });
        if (state.base_resp?.status_code !== 0) {
            return { status: "failed" };
        }
        if (state.status === "Success") {
            const file = await utils.request({
                method: "get",
                url: root + "/files/retrieve",
                headers,
                params: { file_id: state.file_id },
            });
            if (file.base_resp.status_code !== 0) {
                return { status: "failed" };
            }
            return {
                status: "completed",
                result: { url: file.file.download_url },
            };
        }
        if (["Preparing", "Queueing", "Processing"].includes(state.status)) {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    if (videos.length || audios.length || images.length > 2) {
        throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
    }
    const data = {
        model,
        prompt,
        duration: Number(options.seconds),
        resolution: options.resolution.toUpperCase(),
    };
    if (images[0]) {
        data.first_frame_image = await utils.toPublicUrl(images[0]);
    }
    if (images[1]) {
        data.last_frame_image = await utils.toPublicUrl(images[1]);
    }
    const created = await utils.request({
        method: "post",
        url: root + "/video_generation",
        headers,
        data,
    });
    if (created.base_resp.status_code !== 0) {
        throw new Error("video creation failed");
    }
    return { id: created.task_id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,baseUrl:m,apiKey:c,utils:u}=e,h="/v1",f=m.replace(/\/$/,""),b=f.endsWith(h)?f:f.replace(/\/v1$/,"")+h,E={Authorization:"Bearer "+c};if(p){const R=await u.request({method:"get",url:b+"/query/video_generation?task_id="+encodeURIComponent(p),headers:E});if(R.base_resp?.status_code!==0)return{status:"failed"};if(R.status==="Success"){const g=await u.request({method:"get",url:b+"/files/retrieve",headers:E,params:{file_id:R.file_id}});return g.base_resp.status_code!==0?{status:"failed"}:{status:"completed",result:{url:g.file.download_url}}}return["Preparing","Queueing","Processing"].includes(R.status)?{status:"pending"}:{status:"failed"}}if(o.length||n.length||s.length>2)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");const P={model:r,prompt:a,duration:Number(i.seconds),resolution:i.resolution.toUpperCase()};s[0]&&(P.first_frame_image=await u.toPublicUrl(s[0])),s[1]&&(P.last_frame_image=await u.toPublicUrl(s[1]));const U=await u.request({method:"post",url:b+"/video_generation",headers:E,data:P});if(U.base_resp.status_code!==0)throw new Error("video creation failed");return{id:U.task_id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string|undefined} params.options.size 图片像素尺寸，如 1024x1024；自动时未设置
 * @param {string|undefined} params.options.ratio 原始图片比例，如 16:9 或 1024:768；协议支持的比例由脚本转换
 * @param {string|undefined} params.options.resolution 图片预设分辨率档位，如 1K、2K、4K；自定义尺寸未设置，由脚本按需推导
 * @param {string|undefined} params.options.quality 图片质量
 * @param {number} params.options.count 生成图片数量
 * @param {string|undefined} params.options.background transparent 表示透明背景
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<Array<string|{url:string}|{b64_json:string}>>} 图片 URL / data URL 数组，或包含 url / b64_json 的对象数组
 */
async function main(params) {
    const { model, prompt, images, options, utils } = params;
    const data = {
        model,
        prompt,
        n: options.count,
        response_format: "url",
    };
    if (options.ratio) {
        data.aspect_ratio = options.ratio;
    }
    if (options.resolution) {
        data.resolution = options.resolution.toLowerCase();
    }
    if (options.quality) {
        data.quality = options.quality;
    }
    if (images.length) {
        const references = [];
        for (const source of images) {
            references.push({
                type: "image_url",
                url: source.startsWith("blob:") ? await utils.toDataUrl(source) : source,
            });
        }
        if (references.length === 1) {
            data.image = references[0];
        } else {
            data.images = references;
        }
    }
    const result = await utils.http.post(
        images.length ? "/images/edits" : "/images/generations",
        data,
    );
    if (result.error) {
        throw new Error("image request failed");
    }
    return result.data.map(({ url }) => ({ url }));
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,options:o,utils:n}=e,p={model:r,prompt:a,n:o.count,response_format:"url"};if(o.ratio&&(p.aspect_ratio=o.ratio),o.resolution&&(p.resolution=o.resolution.toLowerCase()),o.quality&&(p.quality=o.quality),s.length){const m=[];for(const c of s)m.push({type:"image_url",url:c.startsWith("blob:")?await n.toDataUrl(c):c});m.length===1?p.image=m[0]:p.images=m}const i=await n.http.post(s.length?"/images/edits":"/images/generations",p);if(i.error)throw new Error("image request failed");return i.data.map(({url:m})=>({url:m}))}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        baseUrl,
        apiKey,
        utils,
    } = params;
    // 渠道可填写服务根地址或下方完整路径；保留部署时的子目录。
    const path = "/v1/videos";
    const base = baseUrl.replace(/\\/$/, "");
    const root = base.endsWith(path) ? base : base.replace(/\\/v1$/, "") + path;
    const headers = {
        Authorization: "Bearer " + apiKey,
    };
    if (taskId) {
        const state = await utils.request({
            method: "get",
            url: root + "/" + encodeURIComponent(taskId),
            headers,
        });
        if (state.status === "done" && state.video?.url && state.video.respect_moderation === true) {
            return {
                status: "completed",
                result: { url: state.video.url },
            };
        }
        if (state.status === "pending") {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    const data = {
        model,
        prompt,
    };
    if (videos.length) {
        throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
    }
    data.duration = Number(options.seconds);
    data.aspect_ratio = options.ratio;
    data.resolution = options.resolution;
    data.generate_audio = options.generateAudio;
    const references = [];
    for (const source of images) {
        references.push({
            url: source.startsWith("blob:") ? await utils.toDataUrl(source) : source,
        });
    }
    if (options.mode === "reference") {
        if (references.length) {
            data.reference_images = references;
        }
    } else {
        if (images.length > 2) {
            throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
        }
        if (references[0]) {
            data.image = references[0];
        }
        if (references[1]) {
            data.last_frame = references[1];
        }
    }
    if (audios.length) {
        data.reference_audios = [];
        // 自有音频参考需服务单独开通权限；不改变首尾帧的用途。
        for (const source of audios) {
            data.reference_audios.push({
                url: source.startsWith("blob:") ? await utils.toDataUrl(source) : source,
            });
        }
    }
    const created = await utils.request({
        method: "post",
        url: root + "/generations",
        headers,
        data,
    });
    if (created.error || !created.request_id) {
        throw new Error("video request failed");
    }
    return { id: created.request_id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,baseUrl:m,apiKey:c,utils:u}=e,h="/v1/videos",f=m.replace(/\/$/,""),b=f.endsWith(h)?f:f.replace(/\/v1$/,"")+h,E={Authorization:"Bearer "+c};if(p){const g=await u.request({method:"get",url:b+"/"+encodeURIComponent(p),headers:E});return g.status==="done"&&g.video?.url&&g.video.respect_moderation===!0?{status:"completed",result:{url:g.video.url}}:g.status==="pending"?{status:"pending"}:{status:"failed"}}const P={model:r,prompt:a};if(o.length)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");P.duration=Number(i.seconds),P.aspect_ratio=i.ratio,P.resolution=i.resolution,P.generate_audio=i.generateAudio;const U=[];for(const g of s)U.push({url:g.startsWith("blob:")?await u.toDataUrl(g):g});if(i.mode==="reference")U.length&&(P.reference_images=U);else{if(s.length>2)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");U[0]&&(P.image=U[0]),U[1]&&(P.last_frame=U[1])}if(n.length){P.reference_audios=[];for(const g of n)P.reference_audios.push({url:g.startsWith("blob:")?await u.toDataUrl(g):g})}const R=await u.request({method:"post",url:b+"/generations",headers:E,data:P});if(R.error||!R.request_id)throw new Error("video request failed");return{id:R.request_id}}return t})()],[`/**
 * 由应用调用 main(params)，无需手动调用；按需从 params 解构，新增参数不影响现有写法。
 * 请求配置和请求体按字段换行，嵌套对象分层缩进；长条件、循环及链式处理分行书写。
 * @param {object} params 本次调用的全部参数
 * @param {'image'|'video'|'text'|'audio'} params.capability 当前用途
 * @param {string} params.model 模型名称，不含渠道前缀
 * @param {string} params.baseUrl 渠道服务地址
 * @param {string} params.apiKey 渠道密钥，勿写死在源码中
 * @param {string} params.prompt 本次提示词；生图时已包含系统提示词
 * @param {string} params.systemPrompt 原始系统提示词
 * @param {string} params.reasoningEffort 文本思考程度，auto 表示自动
 * @param {string[]} params.images 参考图片原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.videos 参考视频原始链接（http / blob / data URL），按输入顺序排列
 * @param {string[]} params.audios 参考音频原始链接（http / blob / data URL），按输入顺序排列
 * 素材不预先下载或转换；需要文件或 Base64 时由脚本调用 utils.toBlob / utils.toDataUrl。
 * @param {Array<{role:string,content:string|Array<object>}>} params.messages 文本对话消息，含系统消息
 * @param {string|undefined} params.taskId 视频创建时未设置；查询时为创建返回的 id
 * @param {AbortSignal|undefined} params.signal 取消信号；utils 中的请求自动携带
 * @param {object} params.options 当前用途的生成设置；视频任务查询时为空
 * @param {string} params.options.mode frames 首尾帧；reference 多素材参考
 * @param {string} params.options.seconds 视频时长，单位秒
 * @param {string|null} params.options.size 视频像素尺寸；自动时为 null
 * @param {string} params.options.resolution 视频分辨率，如 720p、1080p
 * @param {string} params.options.ratio 视频比例，如 16:9
 * @param {boolean} params.options.generateAudio 是否生成音频
 * @param {boolean} params.options.watermark 是否添加水印
 * @param {object} params.utils 辅助方法，所有请求自动使用渠道代理与取消信号
 * @param {object} params.utils.http 自动使用渠道密钥的请求方法
 * @param {function(string, object=, object=):Promise<unknown>} params.utils.http.post post(path, body, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string, object=):Promise<unknown>} params.utils.http.get get(path, {headers,params,responseType})，自动 Bearer 鉴权，相对路径接 /v1
 * @param {function(string):string} params.utils.http.url url(path)，生成带 /v1 的请求地址
 * @param {function(object):Promise<unknown>} params.utils.request request({method,url,headers,data,params,responseType,timeout})，自行设置鉴权；相对地址不加 /v1
 * @param {function(object, function):Promise<void>} params.utils.stream stream({url,headers,data}, onEvent)，逐个读取 SSE / JSON 事件，自行设置鉴权
 * @param {(function(string):void)|undefined} params.utils.onDelta 文本用途使用；传截至目前的完整文本
 * @param {function(function, function, object=):Promise<unknown>} params.utils.poll poll(request, extract, {intervalMs,timeoutMs})，extract 返回 null / undefined / false 时继续；默认间隔 2500ms、超时 300000ms
 * @param {function(number):Promise<void>} params.utils.sleep sleep(ms)，可取消的等待
 * @param {function(string|Blob):Promise<Blob>} params.utils.toBlob 将 URL / data URL / File 转成 Blob
 * @param {function(string|Blob):Promise<string>} params.utils.toDataUrl 将 URL / Blob / File 转成 data URL
 * @param {function(string|Blob):Promise<string>} params.utils.toPublicUrl 已有公网 URL 原样返回；其他素材上传至设置中的 S3 兼容对象存储，返回公开链接；未配置时提示补全设置
 * @param {function(string):Promise<string[]>} params.utils.markdownImages 提取 Markdown 中的图片链接（含引用式图片）
 * @param {function(string):Promise<string[]>} params.utils.markdownLinks 提取 Markdown 中的普通链接（含引用式链接与自动链接）
 * @returns {Promise<object|string|Blob>} 创建返回 {id}；查询返回 {status:'pending'|'failed'} 或 {status:'completed',result:{url}}；同步完成也可返回 URL / Blob
 */
async function main(params) {
    const {
        model,
        prompt,
        images,
        videos,
        audios,
        taskId,
        options,
        utils,
    } = params;
    // chenyme/grok2api：创建返回 request_id，查询返回 pending / done / failed。
    if (taskId) {
        const state = await utils.http.get("/videos/" + encodeURIComponent(taskId));
        if (state.error) {
            return { status: "failed" };
        }
        if (state.status === "done" && state.video?.url && state.video.respect_moderation === true) {
            return {
                status: "completed",
                result: { url: state.video.url },
            };
        }
        if (state.status === "pending") {
            return { status: "pending" };
        }
        return { status: "failed" };
    }
    // 尾帧和音视频文件参考不受支持，不丢弃素材或改为其他用途。
    if (
        videos.length ||
        audios.length ||
        (options.mode === "frames" && images.length > 1)
    ) {
        throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
    }
    // duration 接受整数字符串；声音、水印、尾帧等未支持字段不能提交。
    const data = {
        model,
        prompt,
        duration: options.seconds,
        aspect_ratio: options.ratio,
        resolution: options.resolution,
    };
    const references = [];
    for (const source of images) {
        references.push({
            url: source.startsWith("blob:") ? await utils.toDataUrl(source) : source,
        });
    }
    if (references.length) {
        if (options.mode === "reference") {
            data.reference_images = references;
        } else {
            data.image = references[0];
        }
    }
    const created = await utils.http.post("/videos/generations", data);
    if (created.error || !created.request_id) {
        throw new Error("video request failed");
    }
    return { id: created.request_id };
}`,(()=>{async function t(e){const{model:r,prompt:a,images:s,videos:o,audios:n,taskId:p,options:i,utils:m}=e;if(p){const f=await m.http.get("/videos/"+encodeURIComponent(p));return f.error?{status:"failed"}:f.status==="done"&&f.video?.url&&f.video.respect_moderation===!0?{status:"completed",result:{url:f.video.url}}:f.status==="pending"?{status:"pending"}:{status:"failed"}}if(o.length||n.length||i.mode==="frames"&&s.length>1)throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");const c={model:r,prompt:a,duration:i.seconds,aspect_ratio:i.ratio,resolution:i.resolution},u=[];for(const f of s)u.push({url:f.startsWith("blob:")?await m.toDataUrl(f):f});u.length&&(i.mode==="reference"?c.reference_images=u:c.image=u[0]);const h=await m.http.post("/videos/generations",c);if(h.error||!h.request_id)throw new Error("video request failed");return{id:h.request_id}}return t})()]]);function Un(t,e){const r=t.replace(/\/+$/,"");return`${r.toLowerCase().endsWith("/v1")?r:`${r}/v1`}${e}`}function vn(t,e=!1){const r={};return e&&(r["Content-Type"]="application/json"),{...r,...t}}const Mr=/authorization|api-key|apikey|token|secret|^key$/i;function Ct(t){return`${Math.max(1,Math.round(t/1024))} KB`}function et(t){if(typeof t=="string"){const e=t.match(/^data:([^;,]*)[;,]/);return e?`[${e[1]||"数据"}，${Ct(t.length*.75)}]`:t.length>1e3&&/^[A-Za-z0-9+/=_-]+$/.test(t)?`[base64 数据，${Ct(t.length*.75)}]`:t}if(typeof Blob<"u"&&t instanceof Blob)return`[文件 ${t.type||"未知类型"}，${Ct(t.size)}]`;if(t instanceof ArrayBuffer||ArrayBuffer.isView(t))return`[二进制数据，${Ct(t.byteLength)}]`;if(typeof FormData<"u"&&t instanceof FormData){const e={};for(const[r,a]of t.entries()){const s=et(a);e[r]=r in e?[e[r],s].flat():s}return e}return Array.isArray(t)?t.map(et):t&&typeof t=="object"?Object.fromEntries(Object.entries(t).map(([e,r])=>[e,et(r)])):t}function Fr(t){const e=new URL(t);for(const r of[...e.searchParams.keys()])Mr.test(r)&&e.searchParams.set(r,"***");return e.toString()}function zr(t){return Object.fromEntries(Object.entries({...t}).map(([e,r])=>[e,Mr.test(e)?"***":String(r)]))}async function Kr(t,e){if(!e)return O.request(t);const r={method:(t.method||"get").toUpperCase(),url:Fr(O.getUri(t)),headers:zr(t.headers),body:et(t.data)};let a;try{a=await O.request(t)}catch(s){const o=O.isAxiosError(s)?s.response:void 0;throw e({...r,status:o?.status,response:et(o?.data),error:s instanceof Error?s.message:String(s)}),s}return e({...r,status:a.status,response:et(a.data)}),a}function sr(t,e,r){return/^https?:/i.test(e)?r.mapUrl(e):r.mapUrl(Un(t.baseUrl,e.startsWith("/")?e:`/${e}`))}function Sn(t,e,r){const a=async(s,o,n,p)=>{const i=typeof FormData<"u"&&n instanceof FormData,m=await Kr({method:s,url:sr(t,o,e),data:s==="post"?n:void 0,params:p?.params,headers:vn({Authorization:`Bearer ${t.apiKey}`,...p?.headers},s==="post"&&!i&&n!==void 0),responseType:p?.responseType==="blob"?"arraybuffer":p?.responseType||"json",signal:r?.signal},r?.onUpstream);if(m.data?.error)throw new O.AxiosError("Model request failed",void 0,m.config,m.request,m);return p?.responseType==="blob"&&!(m.data instanceof Blob)?new Blob([m.data],{type:m.headers["content-type"]}):m.data};return{url:s=>sr(t,s,e),post:(s,o,n)=>a("post",s,o,n),get:(s,o)=>a("get",s,void 0,o)}}function xn(t,e,r){return async a=>{const s=/^https?:/i.test(a.url)?a.url:t.baseUrl.replace(/\/+$/,"")+"/"+a.url.replace(/^\//,""),o=await Kr({...a,...r?.media?{timeout:0}:{},responseType:a.responseType==="blob"?"arraybuffer":a.responseType,url:e.mapUrl(s),signal:r?.signal},r?.onUpstream);if(o.data?.error)throw new O.AxiosError("Model request failed",void 0,o.config,o.request,o);return a.responseType==="blob"&&!(o.data instanceof Blob)?new Blob([o.data],{type:o.headers["content-type"]}):o.data}}async function kn(t,e,r,a,{signal:s,onUpstream:o}){const n=/^https?:/i.test(r.url)?r.url:t.baseUrl.replace(/\/+$/,"")+"/"+r.url.replace(/^\//,""),p={"Content-Type":"application/json",Accept:"text/event-stream",...r.headers},i={method:"POST",url:Fr(e.mapUrl(n)),headers:zr(p),body:et(r.data)};let m;try{m=await fetch(e.mapUrl(n),{method:"POST",headers:p,body:JSON.stringify(r.data),signal:s})}catch(b){throw o?.({...i,error:b instanceof Error?b.message:String(b)}),b}if(!m.ok){const b=m.headers.get("content-type")?.includes("json")?await m.json():void 0;throw o?.({...i,status:m.status,response:et(b)}),new Error("Stream request failed",{cause:{status:m.status,data:b}})}o?.({...i,status:m.status});const c=b=>{const E=b.response;if(b.error||E?.error||b.type==="error")throw new Error("Stream request failed",{cause:{data:E?.error?E:b}});a(b)};if(!m.headers.get("content-type")?.includes("text/event-stream")){c(await m.json());return}const u=m.body.getReader(),h=new TextDecoder,f=Rn({onEvent:({data:b})=>{b&&b!=="[DONE]"&&c(JSON.parse(b))}});try{for(;;){const{done:b,value:E}=await u.read();if(b)break;f.feed(h.decode(E,{stream:!0}))}f.feed(h.decode()),f.reset({consume:!0})}finally{await u.cancel(),u.releaseLock()}}function $r(t,e){return new Promise((r,a)=>{if(e?.aborted){a(new DOMException("Aborted","AbortError"));return}const s=()=>{clearTimeout(o),a(new DOMException("Aborted","AbortError"))},o=setTimeout(()=>{e?.removeEventListener("abort",s),r()},t);e?.addEventListener("abort",s,{once:!0})})}function An(t,e=!1){return async function(a,s,o){const n=o?.intervalMs??2500,p=o?.timeoutMs??3e5,i=e?1/0:performance.now()+p;for(;;){if(t?.aborted)throw new DOMException("Aborted","AbortError");const m=s(await a());if(m!=null&&m!==!1)return m;if(performance.now()>=i)throw new Error("插件轮询超时，请检查调用脚本或稍后重试");await $r(n,t)}}}async function Qn(t,e){const{config:r,signal:a}=t,s=t.capability==="image"||t.capability==="video";if(a?.aborted)throw new DOMException("Aborted","AbortError");let o=_n.get(t.script);if(!o)try{o=new Function(`"use strict";
${t.script}
return typeof main === "function" ? main : undefined;`)()}catch(n){throw n instanceof EvalError?new nr("MODEL_CONFIG_MISSING","此调用脚本无法在当前页面安全策略下执行，请选择内置调用方式。"):n}if(typeof o!="function")throw new Error("SCRIPT_ENTRY_REQUIRED");return await o({capability:t.capability,model:r.model,baseUrl:r.baseUrl,apiKey:r.apiKey,systemPrompt:r.systemPrompt,reasoningEffort:r.reasoningEffort,prompt:t.prompt??"",images:t.images??[],videos:t.videos??[],audios:t.audios??[],messages:t.messages??[],tools:t.tools,options:t.options??{},taskId:t.taskId,signal:a,utils:{http:Sn(r,e,{signal:a,onUpstream:t.onUpstream}),request:xn(r,e,{signal:a,onUpstream:t.onUpstream,media:s}),stream:(n,p)=>kn(r,e,n,p,{signal:a,onUpstream:t.onUpstream}),onDelta:t.onDelta,runTextAgent:e.runTextAgent,poll:An(a,s),sleep:n=>$r(n,a),toBlob:e.toBlob,toDataUrl:e.toDataUrl,toPublicUrl:e.toPublicUrl,markdownImages:async n=>{const{lexer:p,walkTokens:i}=await xe(async()=>{const{lexer:c,walkTokens:u}=await import("./marked.esm-BdcTX4h1.js");return{lexer:c,walkTokens:u}},[]),m=[];return i(p(n),c=>{c.type==="image"&&m.push(c.href)}),m},markdownLinks:async n=>{const{lexer:p,walkTokens:i}=await xe(async()=>{const{lexer:c,walkTokens:u}=await import("./marked.esm-BdcTX4h1.js");return{lexer:c,walkTokens:u}},[]),m=[];return i(p(n),c=>{c.type==="link"&&m.push(c.href)}),m}}})}function Zn(t){const r=(Array.isArray(t)?t:[t]).map(a=>{if(typeof a=="string")return a;if(a&&typeof a=="object"){const s=a;if(typeof s.dataUrl=="string")return s.dataUrl;if(typeof s.url=="string")return s.url;if(typeof s.b64_json=="string")return`data:image/png;base64,${s.b64_json}`}return""}).filter(Boolean);if(!r.length)throw new nr("MODEL_RESULT_MISSING");return r}export{O as a,Un as b,Rn as c,Zn as n,Qn as r};
