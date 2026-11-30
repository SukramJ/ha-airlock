var W=globalThis,j=W.ShadowRoot&&(W.ShadyCSS===void 0||W.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,se=Symbol(),Ce=new WeakMap,N=class{constructor(e,t,s){if(this._$cssResult$=!0,s!==se)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(j&&e===void 0){let s=t!==void 0&&t.length===1;s&&(e=Ce.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),s&&Ce.set(t,e))}return e}toString(){return this.cssText}},Ee=r=>new N(typeof r=="string"?r:r+"",void 0,se),g=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((s,i,o)=>s+(l=>{if(l._$cssResult$===!0)return l.cssText;if(typeof l=="number")return l;throw Error("Value passed to 'css' function must be a 'css' function result: "+l+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+r[o+1],r[0]);return new N(t,r,se)},Se=(r,e)=>{if(j)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let s=document.createElement("style"),i=W.litNonce;i!==void 0&&s.setAttribute("nonce",i),s.textContent=t.cssText,r.appendChild(s)}},ie=j?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let s of e.cssRules)t+=s.cssText;return Ee(t)})(r):r;var{is:Et,defineProperty:St,getOwnPropertyDescriptor:Tt,getOwnPropertyNames:Pt,getOwnPropertySymbols:Rt,getPrototypeOf:Mt}=Object,D=globalThis,Te=D.trustedTypes,Lt=Te?Te.emptyScript:"",Nt=D.reactiveElementPolyfillSupport,z=(r,e)=>r,ae={toAttribute(r,e){switch(e){case Boolean:r=r?Lt:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},Re=(r,e)=>!Et(r,e),Pe={attribute:!0,type:String,converter:ae,reflect:!1,useDefault:!1,hasChanged:Re};Symbol.metadata??=Symbol("metadata"),D.litPropertyMetadata??=new WeakMap;var k=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Pe){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let s=Symbol(),i=this.getPropertyDescriptor(e,s,t);i!==void 0&&St(this.prototype,e,i)}}static getPropertyDescriptor(e,t,s){let{get:i,set:o}=Tt(this.prototype,e)??{get(){return this[t]},set(l){this[t]=l}};return{get:i,set(l){let h=i?.call(this);o?.call(this,l),this.requestUpdate(e,h,s)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Pe}static _$Ei(){if(this.hasOwnProperty(z("elementProperties")))return;let e=Mt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(z("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(z("properties"))){let t=this.properties,s=[...Pt(t),...Rt(t)];for(let i of s)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[s,i]of t)this.elementProperties.set(s,i)}this._$Eh=new Map;for(let[t,s]of this.elementProperties){let i=this._$Eu(t,s);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let s=new Set(e.flat(1/0).reverse());for(let i of s)t.unshift(ie(i))}else e!==void 0&&t.push(ie(e));return t}static _$Eu(e,t){let s=t.attribute;return s===!1?void 0:typeof s=="string"?s:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let s of t.keys())this.hasOwnProperty(s)&&(e.set(s,this[s]),delete this[s]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Se(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,s){this._$AK(e,s)}_$ET(e,t){let s=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,s);if(i!==void 0&&s.reflect===!0){let o=(s.converter?.toAttribute!==void 0?s.converter:ae).toAttribute(t,s.type);this._$Em=e,o==null?this.removeAttribute(i):this.setAttribute(i,o),this._$Em=null}}_$AK(e,t){let s=this.constructor,i=s._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let o=s.getPropertyOptions(i),l=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:ae;this._$Em=i;let h=l.fromAttribute(t,o.type);this[i]=h??this._$Ej?.get(i)??h,this._$Em=null}}requestUpdate(e,t,s,i=!1,o){if(e!==void 0){let l=this.constructor;if(i===!1&&(o=this[e]),s??=l.getPropertyOptions(e),!((s.hasChanged??Re)(o,t)||s.useDefault&&s.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(l._$Eu(e,s))))return;this.C(e,t,s)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:s,reflect:i,wrapped:o},l){s&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,l??t??this[e]),o!==!0||l!==void 0)||(this._$AL.has(e)||(this.hasUpdated||s||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,o]of this._$Ep)this[i]=o;this._$Ep=void 0}let s=this.constructor.elementProperties;if(s.size>0)for(let[i,o]of s){let{wrapped:l}=o,h=this[i];l!==!0||this._$AL.has(i)||h===void 0||this.C(i,void 0,o,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(s=>s.hostUpdate?.()),this.update(t)):this._$EM()}catch(s){throw e=!1,this._$EM(),s}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};k.elementStyles=[],k.shadowRootOptions={mode:"open"},k[z("elementProperties")]=new Map,k[z("finalized")]=new Map,Nt?.({ReactiveElement:k}),(D.reactiveElementVersions??=[]).push("2.1.2");var ne=globalThis,Me=r=>r,F=ne.trustedTypes,Le=F?F.createPolicy("lit-html",{createHTML:r=>r}):void 0,le="$lit$",x=`lit$${Math.random().toFixed(9).slice(2)}$`,de="?"+x,zt=`<${de}>`,S=document,q=()=>S.createComment(""),U=r=>r===null||typeof r!="object"&&typeof r!="function",ce=Array.isArray,Oe=r=>ce(r)||typeof r?.[Symbol.iterator]=="function",oe=`[ 	
\f\r]`,H=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Ne=/-->/g,ze=/>/g,C=RegExp(`>|${oe}(?:([^\\s"'>=/]+)(${oe}*=${oe}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),He=/'/g,qe=/"/g,Ie=/^(?:script|style|textarea|title)$/i,he=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),a=he(1),er=he(2),tr=he(3),_=Symbol.for("lit-noChange"),n=Symbol.for("lit-nothing"),Ue=new WeakMap,E=S.createTreeWalker(S,129);function We(r,e){if(!ce(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return Le!==void 0?Le.createHTML(e):e}var je=(r,e)=>{let t=r.length-1,s=[],i,o=e===2?"<svg>":e===3?"<math>":"",l=H;for(let h=0;h<t;h++){let d=r[h],u,m,c=-1,f=0;for(;f<d.length&&(l.lastIndex=f,m=l.exec(d),m!==null);)f=l.lastIndex,l===H?m[1]==="!--"?l=Ne:m[1]!==void 0?l=ze:m[2]!==void 0?(Ie.test(m[2])&&(i=RegExp("</"+m[2],"g")),l=C):m[3]!==void 0&&(l=C):l===C?m[0]===">"?(l=i??H,c=-1):m[1]===void 0?c=-2:(c=l.lastIndex-m[2].length,u=m[1],l=m[3]===void 0?C:m[3]==='"'?qe:He):l===qe||l===He?l=C:l===Ne||l===ze?l=H:(l=C,i=void 0);let p=l===C&&r[h+1].startsWith("/>")?" ":"";o+=l===H?d+zt:c>=0?(s.push(u),d.slice(0,c)+le+d.slice(c)+x+p):d+x+(c===-2?h:p)}return[We(r,o+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),s]},O=class r{constructor({strings:e,_$litType$:t},s){let i;this.parts=[];let o=0,l=0,h=e.length-1,d=this.parts,[u,m]=je(e,t);if(this.el=r.createElement(u,s),E.currentNode=this.el.content,t===2||t===3){let c=this.el.content.firstChild;c.replaceWith(...c.childNodes)}for(;(i=E.nextNode())!==null&&d.length<h;){if(i.nodeType===1){if(i.hasAttributes())for(let c of i.getAttributeNames())if(c.endsWith(le)){let f=m[l++],p=i.getAttribute(c).split(x),b=/([.?@])?(.*)/.exec(f);d.push({type:1,index:o,name:b[2],strings:p,ctor:b[1]==="."?V:b[1]==="?"?J:b[1]==="@"?K:P}),i.removeAttribute(c)}else c.startsWith(x)&&(d.push({type:6,index:o}),i.removeAttribute(c));if(Ie.test(i.tagName)){let c=i.textContent.split(x),f=c.length-1;if(f>0){i.textContent=F?F.emptyScript:"";for(let p=0;p<f;p++)i.append(c[p],q()),E.nextNode(),d.push({type:2,index:++o});i.append(c[f],q())}}}else if(i.nodeType===8)if(i.data===de)d.push({type:2,index:o});else{let c=-1;for(;(c=i.data.indexOf(x,c+1))!==-1;)d.push({type:7,index:o}),c+=x.length-1}o++}}static createElement(e,t){let s=S.createElement("template");return s.innerHTML=e,s}};function T(r,e,t=r,s){if(e===_)return e;let i=s!==void 0?t._$Co?.[s]:t._$Cl,o=U(e)?void 0:e._$litDirective$;return i?.constructor!==o&&(i?._$AO?.(!1),o===void 0?i=void 0:(i=new o(r),i._$AT(r,t,s)),s!==void 0?(t._$Co??=[])[s]=i:t._$Cl=i),i!==void 0&&(e=T(r,i._$AS(r,e.values),i,s)),e}var B=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:s}=this._$AD,i=(e?.creationScope??S).importNode(t,!0);E.currentNode=i;let o=E.nextNode(),l=0,h=0,d=s[0];for(;d!==void 0;){if(l===d.index){let u;d.type===2?u=new R(o,o.nextSibling,this,e):d.type===1?u=new d.ctor(o,d.name,d.strings,this,e):d.type===6&&(u=new Z(o,this,e)),this._$AV.push(u),d=s[++h]}l!==d?.index&&(o=E.nextNode(),l++)}return E.currentNode=S,i}p(e){let t=0;for(let s of this._$AV)s!==void 0&&(s.strings!==void 0?(s._$AI(e,s,t),t+=s.strings.length-2):s._$AI(e[t])),t++}},R=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,s,i){this.type=2,this._$AH=n,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=s,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=T(this,e,t),U(e)?e===n||e==null||e===""?(this._$AH!==n&&this._$AR(),this._$AH=n):e!==this._$AH&&e!==_&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Oe(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==n&&U(this._$AH)?this._$AA.nextSibling.data=e:this.T(S.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:s}=e,i=typeof s=="number"?this._$AC(e):(s.el===void 0&&(s.el=O.createElement(We(s.h,s.h[0]),this.options)),s);if(this._$AH?._$AD===i)this._$AH.p(t);else{let o=new B(i,this),l=o.u(this.options);o.p(t),this.T(l),this._$AH=o}}_$AC(e){let t=Ue.get(e.strings);return t===void 0&&Ue.set(e.strings,t=new O(e)),t}k(e){ce(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,s,i=0;for(let o of e)i===t.length?t.push(s=new r(this.O(q()),this.O(q()),this,this.options)):s=t[i],s._$AI(o),i++;i<t.length&&(this._$AR(s&&s._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let s=Me(e).nextSibling;Me(e).remove(),e=s}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},P=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,s,i,o){this.type=1,this._$AH=n,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=o,s.length>2||s[0]!==""||s[1]!==""?(this._$AH=Array(s.length-1).fill(new String),this.strings=s):this._$AH=n}_$AI(e,t=this,s,i){let o=this.strings,l=!1;if(o===void 0)e=T(this,e,t,0),l=!U(e)||e!==this._$AH&&e!==_,l&&(this._$AH=e);else{let h=e,d,u;for(e=o[0],d=0;d<o.length-1;d++)u=T(this,h[s+d],t,d),u===_&&(u=this._$AH[d]),l||=!U(u)||u!==this._$AH[d],u===n?e=n:e!==n&&(e+=(u??"")+o[d+1]),this._$AH[d]=u}l&&!i&&this.j(e)}j(e){e===n?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},V=class extends P{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===n?void 0:e}},J=class extends P{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==n)}},K=class extends P{constructor(e,t,s,i,o){super(e,t,s,i,o),this.type=5}_$AI(e,t=this){if((e=T(this,e,t,0)??n)===_)return;let s=this._$AH,i=e===n&&s!==n||e.capture!==s.capture||e.once!==s.once||e.passive!==s.passive,o=e!==n&&(s===n||i);i&&this.element.removeEventListener(this.name,this,s),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Z=class{constructor(e,t,s){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=s}get _$AU(){return this._$AM._$AU}_$AI(e){T(this,e)}},De={M:le,P:x,A:de,C:1,L:je,R:B,D:Oe,V:T,I:R,H:P,N:J,U:K,B:V,F:Z},Ht=ne.litHtmlPolyfillSupport;Ht?.(O,R),(ne.litHtmlVersions??=[]).push("3.3.3");var Fe=(r,e,t)=>{let s=t?.renderBefore??e,i=s._$litPart$;if(i===void 0){let o=t?.renderBefore??null;s._$litPart$=i=new R(e.insertBefore(q(),o),o,void 0,t??{})}return i._$AI(r),i};var pe=globalThis,v=class extends k{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Fe(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return _}};v._$litElement$=!0,v.finalized=!0,pe.litElementHydrateSupport?.({LitElement:v});var qt=pe.litElementPolyfillSupport;qt?.({LitElement:v});(pe.litElementVersions??=[]).push("4.2.2");var Ut=document.querySelector('meta[name="airlock-token"]'),Be=Ut?.content??"",ue=class extends Error{status;constructor(e,t){super(t),this.status=e}};function $(r){return Ve(r,{headers:{"X-Airlock-Token":Be,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function y(r,e){return Ve(r,{method:"POST",headers:{"X-Airlock-Token":Be,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function Ve(r,e){let t=await fetch(r,e);if(!t.ok){let s=`The server answered ${t.status}.`;try{let i=await t.json();typeof i.error=="string"&&i.error!==""&&(s=i.error)}catch{}throw new ue(t.status,s)}return await t.json()}var Je=()=>$("api/v1/status"),G=["read","control","configure:entity","configure:helper"],fe=()=>$("api/v1/clients");async function X(){let r=await fe(),e=[];for(let t of r.clients??[])e.some(s=>s.id===t.id&&s.profile===t.profile)||e.push(t);return e.sort((t,s)=>t.id===s.id?t.profile.localeCompare(s.profile):t.id<s.id?-1:1),{clients:e}}var Ke=()=>$("api/v1/clients/waiting");function Ze(r,e,t){return y("api/v1/clients/decide",{code:r,approve:e,profile:t})}function Ge(r){return y("api/v1/halt",{engage:r})}function Xe(r){return y("api/v1/clients/revoke",{grant:r})}function Qe(r,e,t){let s=new URLSearchParams({client:r});return e!==""&&s.set("area",e),t!==""&&s.set("domain",t),$(`api/v1/in-force?${s.toString()}`)}function Ye(r,e){let t=new URLSearchParams({entity:r,client:e});return $(`api/v1/explain?${t.toString()}`)}var et=()=>$("api/v1/tools");function tt(r,e,t){return y("api/v1/what-if",{client:r,tool:e,arguments:t})}function rt(r){return $(r>0?`api/v1/audit?before=${r}`:"api/v1/audit")}var st=()=>$("api/v1/changes");function it(r){return y("api/v1/changes/undo",{id:r})}var at=()=>$("api/v1/approvals");function ot(r,e){return y("api/v1/approvals/decide",{id:r,approve:e})}var nt=()=>$("api/v1/rules");function lt(r,e){return y("api/v1/rules/check",{base:r,rules:e})}function dt(r,e,t){return y("api/v1/rules",{base:r,rules:e,shown:t})}function ct(r){return y("api/v1/rules/accept",{shown:r})}function ht(){return y("api/v1/rules/reset",{})}var pt=()=>$("api/v1/presets");var Ot=1e4;function It(r){return r<60?`${r} s`:`${Math.floor(r/60)} min ${r%60} s`}function Wt(r){return r.change?r.change.creation?"Creates":r.change.deletion?"Deletes":"Changes":""}var ge=class extends v{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section {
      border-top: 1px solid var(--divider-color);
      padding: var(--ha-space-3) 0;
    }
    section:first-of-type {
      border-top: none;
      padding-top: 0;
    }
    dl {
      display: grid;
      grid-template-columns: max-content 1fr;
      gap: var(--ha-space-1) var(--ha-space-4);
      margin: 0 0 var(--ha-space-3);
    }
    dt {
      color: var(--secondary-text-color);
    }
    dd {
      margin: 0;
      overflow-wrap: anywhere;
    }
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      margin-right: var(--ha-space-2);
      cursor: pointer;
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .done {
      border-left: 4px solid var(--success-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    small,
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      width: 100%;
      font-size: var(--ha-font-size-s);
      margin: var(--ha-space-2) 0;
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
      overflow-wrap: anywhere;
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Ot)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await at();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await ot(e,t),this.message=t?"Approved. The call runs when the application repeats it.":"Denied. The call does not run.",this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.busy="",await this.load()}}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:n}
      ${this.waiting?this.renderList(this.waiting):n}
    `}renderList(e){return e.length===0?a`<p>No call is waiting.</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return a`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(s=>a`<dt>Entity</dt>
              <dd>${s.id}${s.name?` — ${s.name}`:""}</dd>
              <dt>State now</dt>
              <dd>${s.known?s.state:"not known"}</dd>`)}
        ${t?a`<dt>${Wt(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:n}
        <dt>Requested by</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>Tool</dt>
        <dd>${e.tool}</dd>
        <dt>Arguments</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>Waiting since</dt>
        <dd>${It(e.waiting_seconds)}</dd>
      </dl>
      ${t?a`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>Field</th>
                    <th>${t.creation?"—":"Now"}</th>
                    <th>${t.deletion?"—":"After"}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(s=>this.renderRow(s))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${t.creation?"This object is new: every value in the table was chosen by the application. ":`The column "Now" was read from Home Assistant by ha-airlock${t.deletion?"":'; the column "After" is what the application asks for'}. If the object changes before the call runs, the approval does not apply. `}${t.note??""}
            </p>`:n}
      <p class="note">
        The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for
        exactly this call, once.
      </p>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!0)}}>
        ${this.busy===e.id?"Sending …":"Approve"}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!1)}}>Deny</button>
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:n}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:n}</td>
    </tr>`}};customElements.define("airlock-approvals",ge);var ut=400;function jt(r){if(r==null)return"";let e=JSON.stringify(r),t=Array.from(e);return t.length>ut?`${t.slice(0,ut).join("")} …`:e}function Dt(r){return r.replace("T"," ").replace(/(\.\d+)?Z$/,"")}var ve=class extends v{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=g`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    .nav {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-2);
      margin-bottom: var(--ha-space-3);
    }
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      cursor: pointer;
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .ok {
      color: var(--success-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      width: 100%;
      font-size: var(--ha-font-size-s);
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
      white-space: nowrap;
    }
    td {
      overflow-wrap: anywhere;
    }
    td.nowrap {
      white-space: nowrap;
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    small {
      color: var(--secondary-text-color);
    }
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let s=await rt(e);if(t!==this.request)return;this.page=s,this.from=e,this.error=""}catch(s){t===this.request&&(this.error=s instanceof Error?s.message:String(s))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${e?this.renderPage(e):n}
    `}renderPage(e){return a`
      ${e.broken?a`<div class="alert" role="alert">
            <strong>The audit log is not intact.</strong> ${e.broken}. The records below are the ones before the
            break.
          </div>`:a`<p class="ok">
            The chain holds for all ${e.verified} records, and the file ends with the last line this server wrote.
          </p>`}
      <p class="note">
        Times are UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in
        full.
      </p>
      <div class="nav">
        <button ?disabled=${this.loading} @click=${()=>{this.load(0)}}>
          ${this.from===0?"Reload":"Newest"}
        </button>
        <button ?disabled=${this.loading||e.older===0} @click=${()=>{this.load(e.older)}}>
          Older records
        </button>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>Time</th>
              <th>Event</th>
              <th>Application</th>
              <th>Tool</th>
              <th>Decision</th>
              <th>Result</th>
            </tr>
          </thead>
          <tbody>
            ${e.records.length===0?a`<tr>
                  <td colspan="7">${this.from===0?"Nothing is recorded yet.":"No older record."}</td>
                </tr>`:e.records.map(t=>this.renderRecord(t))}
          </tbody>
        </table>
      </div>
    `}renderRecord(e){let t=jt(e.arguments),s=e.rules??[];return a`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap">${Dt(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?a`<br /><small>by ${e.approver}</small>`:n}</td>
      <td>${e.tool??""}${t?a`<br /><code>${t}</code>`:n}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${e.omitted} omitted`:""}
        ${s.length>0?a`<br /><small>${s.join(", ")}</small>`:n}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?a`<br /><small>${e.duration_ms} ms</small>`:n}
      </td>
    </tr>`}};customElements.define("airlock-audit",ve);var me=class extends v{static properties={header:{}};constructor(){super(),this.header=""}static styles=g`
    :host {
      display: block;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-card-border-radius);
    }
    h2 {
      margin: 0;
      padding: var(--ha-space-4) var(--ha-space-4) 0;
      font-size: var(--ha-font-size-xl);
      font-weight: 400;
    }
    .content {
      padding: var(--ha-space-4);
    }
  `;render(){return a`${this.header?a`<h2>${this.header}</h2>`:null}
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",me);function ft(r){return r.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")}function Ft(r){return r.change.creation?"Created":r.change.deletion?"Deleted":"Changed"}var be=class extends v{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section {
      border-top: 1px solid var(--divider-color);
      padding: var(--ha-space-3) 0;
    }
    section:first-of-type {
      border-top: none;
      padding-top: 0;
    }
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      cursor: pointer;
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .done {
      border-left: 4px solid var(--success-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .warn {
      color: var(--error-color);
    }
    small,
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      width: 100%;
      font-size: var(--ha-font-size-s);
      margin: var(--ha-space-2) 0;
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
      overflow-wrap: anywhere;
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await st();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await it(e),this.message="Undone. The object is as it was before the change.",this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:n}
      ${this.made?this.renderList(this.made):n}
    `}renderList(e){return e.length===0?a`<p>No configuration was changed through ha-airlock.</p>`:a`
      <p class="note">
        Times are UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo
        writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.
      </p>
      ${e.map(t=>this.renderChange(t))}
    `}renderChange(e){let t=e.change;return a`<section>
      <p>
        <strong>${Ft(e)} ${t.kind}${t.object?` ${t.object}`:""}</strong>
        ${e.failed?a`<span class="warn">— not made: ${e.failed}</span>`:e.undone?a`— undone ${ft(e.undone.time)} <small>by ${e.undone.by}</small>`:n}
        <br /><small
          >${ft(e.time)} · ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
        >
      </p>
      <details>
        <summary>Before and after</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>Field</th>
                <th>Before</th>
                <th>After</th>
              </tr>
            </thead>
            <tbody>
              ${t.rows.map(s=>this.renderRow(s))}
            </tbody>
          </table>
        </div>
      </details>
      ${e.undoable?a`<button ?disabled=${this.busy!==""} @click=${()=>{this.undo(e.id)}}>
            ${this.busy===e.id?"Undoing …":"Undo"}
          </button>`:n}
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:n}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:n}</td>
    </tr>`}};customElements.define("airlock-changes",be);var gt={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},vt=r=>(...e)=>({_$litDirective$:r,values:e}),Q=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,s){this._$Ct=e,this._$AM=t,this._$Ci=s}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Bt}=De,mt=r=>r;var bt=()=>document.createComment(""),M=(r,e,t)=>{let s=r._$AA.parentNode,i=e===void 0?r._$AB:e._$AA;if(t===void 0){let o=s.insertBefore(bt(),i),l=s.insertBefore(bt(),i);t=new Bt(o,l,r,r.options)}else{let o=t._$AB.nextSibling,l=t._$AM,h=l!==r;if(h){let d;t._$AQ?.(r),t._$AM=r,t._$AP!==void 0&&(d=r._$AU)!==l._$AU&&t._$AP(d)}if(o!==i||h){let d=t._$AA;for(;d!==o;){let u=mt(d).nextSibling;mt(s).insertBefore(d,i),d=u}}}return t},A=(r,e,t=r)=>(r._$AI(e,t),r),Vt={},$t=(r,e=Vt)=>r._$AH=e,yt=r=>r._$AH,Y=r=>{r._$AR(),r._$AA.remove()};var wt=(r,e,t)=>{let s=new Map;for(let i=e;i<=t;i++)s.set(r[i],i);return s},$e=vt(class extends Q{constructor(r){if(super(r),r.type!==gt.CHILD)throw Error("repeat() can only be used in text expressions")}dt(r,e,t){let s;t===void 0?t=e:e!==void 0&&(s=e);let i=[],o=[],l=0;for(let h of r)i[l]=s?s(h,l):l,o[l]=t(h,l),l++;return{values:o,keys:i}}render(r,e,t){return this.dt(r,e,t).values}update(r,[e,t,s]){let i=yt(r),{values:o,keys:l}=this.dt(e,t,s);if(!Array.isArray(i))return this.ut=l,o;let h=this.ut??=[],d=[],u,m,c=0,f=i.length-1,p=0,b=o.length-1;for(;c<=f&&p<=b;)if(i[c]===null)c++;else if(i[f]===null)f--;else if(h[c]===l[p])d[p]=A(i[c],o[p]),c++,p++;else if(h[f]===l[b])d[b]=A(i[f],o[b]),f--,b--;else if(h[c]===l[b])d[b]=A(i[c],o[b]),M(r,d[b+1],i[c]),c++,b--;else if(h[f]===l[p])d[p]=A(i[f],o[p]),M(r,i[c],i[f]),f--,p++;else if(u===void 0&&(u=wt(l,p,b),m=wt(h,c,f)),u.has(h[c]))if(u.has(h[f])){let w=m.get(l[p]),re=w!==void 0?i[w]:null;if(re===null){let Ae=M(r,i[c]);A(Ae,o[p]),d[p]=Ae}else d[p]=A(re,o[p]),M(r,i[c],re),i[w]=null;p++}else Y(i[f]),f--;else Y(i[c]),c++;for(;p<=b;){let w=M(r,d[b+1]);A(w,o[p]),d[p++]=w}for(;c<=f;){let w=i[c++];w!==null&&Y(w)}return this.ut=l,$t(r,d),_}});var Jt=1e4;function kt(r){return r.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")+" UTC"}function Kt(r){return r<60?`${r} s`:`${Math.floor(r/60)} min ${r%60} s`}var ye=class extends v{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
    :host {
      display: block;
    }
    h3 {
      font-size: var(--ha-font-size-m);
      font-weight: var(--ha-font-weight-medium);
      margin: var(--ha-space-3) 0 var(--ha-space-2);
    }
    h3:first-of-type {
      margin-top: 0;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section {
      border-top: 1px solid var(--divider-color);
      padding: var(--ha-space-3) 0;
    }
    dl {
      display: grid;
      grid-template-columns: max-content 1fr;
      gap: var(--ha-space-1) var(--ha-space-4);
      margin: 0 0 var(--ha-space-3);
    }
    dt {
      color: var(--secondary-text-color);
    }
    dd {
      margin: 0;
      overflow-wrap: anywhere;
    }
    .code {
      font-size: 1.6rem;
      letter-spacing: 0.15em;
      font-weight: var(--ha-font-weight-medium);
      margin-bottom: var(--ha-space-2);
    }
    select,
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      margin-right: var(--ha-space-2);
    }
    button {
      cursor: pointer;
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .warn {
      color: var(--error-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .done {
      border-left: 4px solid var(--success-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Jt)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([Ke(),fe()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=s.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let s=t?this.chosen[e]??"":"";this.press(e,async()=>(await Ze(e,t,s),t?`Approved with the profile ${s}. The application continues on its own.`:"Denied. The application is told so."))}revoke(e){this.press(e,async()=>(await Xe(e),"Access revoked. The application's tokens no longer work."))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:n}
      ${this.waiting?this.renderWaiting(this.waiting):n}
      ${this.approved?this.renderApproved(this.approved):n}
    `}renderWaiting(e){return a`<h3>Waiting for your approval</h3>
      ${e.length===0?a`<p>No application is waiting.</p>`:$e(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return a`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>Application</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>Identified by</dt>
        <dd>${e.client_host}</dd>
        <dt>Answer goes to</dt>
        <dd>
          ${e.redirect_host}${e.loopback?a` <span class="warn"
                >— an address on the computer running the application. Any program on that computer can claim to
                be this application.</span
              >`:n}
        </dd>
        <dt>Waiting since</dt>
        <dd>${Kt(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">
        Approve only if you started this yourself just now and the code above is the one your browser shows.
      </p>
      <label
        >Profile
        <select @change=${s=>this.onProfile(e.code,s)}>
          <option value="" ?selected=${t===""}>choose …</option>
          ${this.profiles.map(s=>a`<option value=${s} ?selected=${s===t}>${s}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?"Sending …":"Approve"}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>Deny</button>
    </section>`}renderApproved(e){return a`<h3>Approved</h3>
      ${e.length===0?a`<p>No application is approved.</p>`:$e(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return a`<section>
      <dl>
        <dt>Application</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>Profile</dt>
        <dd>${e.profile}</dd>
        <dt>Approved</dt>
        <dd>${kt(e.created)}</dd>
        <dt>Last used</dt>
        <dd>${kt(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?a`<p>Revoke this access? The application's tokens stop working at once.</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?"Sending …":"Revoke"}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>Cancel</button>`:a`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>Revoke access</button>`}
    </section>`}};customElements.define("airlock-clients",ye);var ee=g`
  .chip {
    display: inline-block;
    padding: 0 var(--ha-space-2);
    border-radius: 10px;
    color: #ffffff;
    font-weight: var(--ha-font-weight-medium);
  }
  .chip.allow {
    background: var(--success-color);
  }
  .chip.ask {
    background: var(--warning-color);
    color: #141414;
  }
  .chip.deny {
    background: var(--error-color);
  }
  .marker {
    display: inline-block;
    margin-left: var(--ha-space-1);
    padding: 0 var(--ha-space-1);
    border: 1px solid var(--divider-color);
    border-radius: 4px;
    color: var(--secondary-text-color);
  }
  .rules {
    display: block;
    color: var(--secondary-text-color);
  }
`;function L(r){let e=r.effect==="allow"||r.effect==="ask"||r.effect==="deny",t=r.rules??[];return a`${r.effect?a`<span class="chip ${e?r.effect:""}">${r.effect}</span>`:n}${r.no_match?a`<span class="marker">no rule</span>`:n}${r.raised?a`<span class="marker">raised</span>`:n}
    ${r.stop?a`<span class="rules">stop: ${r.stop}</span>`:t.length>0?a`<span class="rules">${t.join(", ")}</span>`:n}`}var we=class extends v{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[ee,g`
    :host {
      display: block;
    }
    form {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-2) var(--ha-space-3);
      align-items: end;
      margin-bottom: var(--ha-space-3);
    }
    label {
      display: grid;
      gap: var(--ha-space-1);
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    select,
    input,
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
    }
    button.apply {
      background: var(--primary-color);
      border-color: var(--primary-color);
      color: #ffffff;
      cursor: pointer;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    .meta {
      display: grid;
      grid-template-columns: max-content 1fr;
      gap: var(--ha-space-1) var(--ha-space-3);
      margin: 0 0 var(--ha-space-3);
    }
    dt {
      color: var(--secondary-text-color);
    }
    dd {
      margin: 0;
      overflow-wrap: anywhere;
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      min-width: 100%;
      font-size: var(--ha-font-size-s);
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
      white-space: nowrap;
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
    }
    tbody tr {
      cursor: pointer;
    }
    tbody tr:hover,
    tbody tr.selected {
      background: var(--secondary-background-color);
    }
    button.entity {
      border: none;
      background: none;
      padding: 0;
      cursor: pointer;
      text-align: left;
      font-family: monospace;
      font-size: var(--ha-font-size-s);
    }
    .absent {
      color: var(--secondary-text-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .explain {
      margin-top: var(--ha-space-4);
      padding-top: var(--ha-space-3);
      border-top: 1px solid var(--divider-color);
    }
    h3 {
      margin: 0 0 var(--ha-space-2);
      font-size: var(--ha-font-size-l);
      font-weight: var(--ha-font-weight-medium);
      overflow-wrap: anywhere;
    }
    h4 {
      margin: var(--ha-space-3) 0 var(--ha-space-1);
      font-size: var(--ha-font-size-m);
      font-weight: var(--ha-font-weight-medium);
    }
    ul {
      margin: 0;
      padding-left: var(--ha-space-4);
    }
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await X();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let s=this.clients[0];s!==void 0&&(this.client=s.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await Qe(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,s=this.client;this.explain=void 0;try{let i=await Ye(e,s);if(t!==this.request)return;this.explain=i,this.error=""}catch(i){t===this.request&&this.fail(i)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:n:this.clients.length===0?a`<p>No MCP client is approved yet, so no rules apply to one.</p>`:a`
      <form @submit=${this.onSubmit}>
        <label
          >Client
          <select @change=${this.onClient}>
            ${this.clients.map(e=>a`<option value=${e.id} ?selected=${e.id===this.client}>
                  ${e.name||e.id} (${e.profile})
                </option>`)}
          </select>
        </label>
        <label
          >Area
          <input name="area" .value=${this.area} placeholder="area id" autocomplete="off" />
        </label>
        <label
          >Domain
          <input name="domain" .value=${this.domain} placeholder="domain" autocomplete="off" />
        </label>
        <button class="apply" type="submit">Show</button>
      </form>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.loading?a`<p>Loading…</p>`:n}
      ${this.inForce?this.renderInForce(this.inForce):n}
      ${this.explain?this.renderExplain(this.explain):n}
    `}renderInForce(e){let t=e.rows??[],s=this.explain?.row.entity_id;return a`
      <dl class="meta">
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>Profile</dt>
        <dd>${e.client.profile}</dd>
        <dt>List tools</dt>
        <dd>${L(e.list_runs)}</dd>
      </dl>
      ${t.length===0?a`<p>No entity matches.</p>`:a`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>Entity</th>
                  <th>Area</th>
                  ${G.map(i=>a`<th>${i}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(i=>this.renderRow(i,i.entity_id===s))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return a`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||a`<span class="absent">—</span>`}</td>
      ${G.map(i=>{let o=e.classes[i];return a`<td>
          ${o?L(o):a`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,s=i=>(i??[]).length>0?(i??[]).join(", "):"—";return a`<section class="explain">
      <h3>${t.entity_id}</h3>
      <dl class="meta">
        <dt>In registry</dt>
        <dd>${t.in_registry?"yes":"no"}</dd>
        <dt>Devices</dt>
        <dd>${s(t.devices)}</dd>
        <dt>Area</dt>
        <dd>${t.area||"—"}</dd>
        <dt>Floor</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>Labels</dt>
        <dd>${s(t.labels)}</dd>
        <dt>Device class</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>Integration</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>Entity category</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${G.map(i=>{let o=e.row.classes[i];if(o===void 0)return n;let l=e.matches[i]??[];return a`<h4>${i}: ${L(o)}</h4>
          ${l.length===0?a`<p class="absent">No rule matches.</p>`:a`<ul>
                ${l.map(h=>a`<li><code>${h.rule}</code>: ${h.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",we);function I(r){return r instanceof Error?r.message:String(r)}function te(r){let e=r.clients.client?`client ${r.clients.client}`:r.clients.profile?`profile ${r.clients.profile}`:"every client";return`${r.name} (${r.id}): ${r.effect} ${r.classes.join(", ")} for ${e}${r.enabled?"":", switched off"}`}var ke=class extends v{static properties={set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1}static styles=g`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    h3 {
      font-size: var(--ha-font-size-m);
      font-weight: var(--ha-font-weight-medium);
      margin: var(--ha-space-4) 0 var(--ha-space-2);
    }
    textarea,
    pre {
      box-sizing: border-box;
      width: 100%;
      font-family: var(--ha-font-family-code, monospace);
      font-size: var(--ha-font-size-s);
      color: var(--primary-text-color);
      background: var(--secondary-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-2);
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      margin: var(--ha-space-2) var(--ha-space-2) 0 0;
      cursor: pointer;
    }
    button.stop {
      color: var(--error-color);
      border-color: var(--error-color);
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .done {
      border-left: 4px solid var(--success-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .loosens {
      color: var(--error-color);
      font-weight: var(--ha-font-weight-medium);
    }
    small,
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    ul {
      margin: 0 0 var(--ha-space-3);
      padding-left: var(--ha-space-5, 20px);
    }
    li {
      overflow-wrap: anywhere;
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      width: 100%;
      font-size: var(--ha-font-size-s);
      margin: var(--ha-space-2) 0;
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
      overflow-wrap: anywhere;
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
  `;connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets()}async load(e){try{let t=await nt();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=I(t)}}async loadPresets(){try{this.presets=(await pt()).presets}catch(e){this.error=I(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await lt(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=I(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply";return}this.busy=!0,this.confirm="";try{let t=await dt(this.set.hash,this.checkedText,e.shown);this.message=`Applied: ${t.count} rules are in force, recorded in the audit log.`,this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=I(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||!this.set)){if(this.confirm!==e){this.confirm=e;return}this.busy=!0,this.confirm="";try{e==="accept"?(await ct(this.set.hash),this.message="Accepted: the stored rules are in force again, and your acceptance is recorded."):(await ht(),this.message='Reset: the only rule is "Read everything", and the reset is recorded.'),this.failure="",this.changed()}catch(t){this.failure=I(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure="The draft is not JSON; correct it before adding a preset.";return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure="The draft holds no list of rules; correct it before adding a preset.";return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=`"${e.name}" is added to the draft. Check it to see what it changes, then apply it.`}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:n}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):n}
    `}renderBroken(e){return a`
      <div class="alert" role="alert"><strong>Every tool call is refused.</strong> ${e.broken}</div>
      ${e.acceptable?a`<p>
              Below are the stored rules as they would be in force. Accept them only if you know who changed them, and
              why.
            </p>
            <pre>${e.text}</pre>
            <button ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?"Press again to accept: these rules decide every call":"Accept these rules"}
            </button>`:e.text?a`<p>The stored file cannot be used, so it cannot be accepted. It reads:</p>
              <pre>${e.text}</pre>`:n}
      <button class="stop" ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?'Press again to reset: only "Read everything" stays':'Reset to "Read everything"'}
      </button>
      ${this.confirm?a`<button @click=${()=>this.confirm=""}>Cancel</button>`:n}
    `}renderEditor(e){let t=this.draft!==e.text;return a`
      <p>
        ${e.count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a
        call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits
        for approval.
      </p>
      <label for="draft" class="note">Draft (the rules as JSON)</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>
      <div>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>Check</button>
        <button
          class=${this.checked?.loosens?"stop":""}
          ?disabled=${this.busy||!this.applicable()}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?"Press again to apply: this loosens the rules":"Apply"}
        </button>
        ${this.confirm?a`<button @click=${()=>this.confirm=""}>Cancel</button>`:n}
        <button ?disabled=${this.busy} @click=${()=>{this.load(!0)}}>
          ${t?"Discard the draft":"Read the rules again"}
        </button>
      </div>
      <p class="note">
        Apply is offered once the draft is checked, and only for the text that was checked. Hash of the rules in force:
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):n} ${this.renderPresets()}
    `}renderChecked(e){if(!e.valid)return a`<div class="alert" role="alert">The draft cannot be applied: ${e.error}</div>`;let t=e.rules,s=t.added.length+t.removed.length+t.changed.length===0;return a`
      <h3>What the draft changes</h3>
      ${this.checkedText!==this.draft?a`<div class="alert" role="alert">The draft was edited after the check. Check it again.</div>`:n}
      ${e.stale?a`<div class="alert" role="alert">
            The rules in force changed since this page read them. Discard the draft or copy it, and start from the rules
            in force.
          </div>`:n}
      ${e.loosens?a`<p class="loosens">This draft loosens the rules: it lets calls run that are refused or wait now.</p>`:n}
      ${s?a`<p>No rule changes.</p>`:n}
      ${t.added.length?a`<p>Added:</p>
            <ul>
              ${t.added.map(i=>this.renderLine(te(i.rule),i.loosens))}
            </ul>`:n}
      ${t.removed.length?a`<p>Removed:</p>
            <ul>
              ${t.removed.map(i=>this.renderLine(te(i.rule),i.loosens))}
            </ul>`:n}
      ${t.changed.length?a`<p>Changed:</p>
            <ul>
              ${t.changed.map(i=>this.renderLine(`${te(i.before)} → ${te(i.after)}`,i.loosens))}
            </ul>`:n}
      ${this.renderEffects(e)}
    `}renderLine(e,t){return a`<li>${e}${t?a` <span class="loosens">— loosens</span>`:n}</li>`}renderEffects(e){return e.unread?a`<p class="note">
        What it changes for each entity could not be read: Home Assistant could not be read: ${e.unread}. The rules above
        are compared all the same.
      </p>`:e.effects.length===0?a`<p class="note">For the approved applications, no entity is decided otherwise.</p>`:a`<p>For the approved applications, these entities are decided otherwise:</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>Application</th>
              <th>Class</th>
              <th>From</th>
              <th>To</th>
              <th>Entities</th>
            </tr>
          </thead>
          <tbody>
            ${e.effects.map(t=>this.renderEffect(t))}
          </tbody>
        </table>
      </div>
      <p class="note">Tools that name no entity are compared by the rules above only.</p>`}renderEffect(e){let t=e.count-e.examples.length;return a`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${e.class}</td>
      <td>${e.from}</td>
      <td class=${e.loosens?"loosens":""}>${e.to}</td>
      <td>${e.count}: ${e.examples.join(", ")}${t>0?` and ${t} more`:""}</td>
    </tr>`}renderPresets(){return this.presets.length===0?n:a`<h3>Presets</h3>
      <p class="note">A preset is added to the draft; check the draft and apply it to put it in force.</p>
      ${this.presets.map(e=>a`<p>
            <strong>${e.name}</strong>: ${e.description}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>Add to the draft</button>
          </p>`)}`}};customElements.define("airlock-rules",ke);var xt={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function Zt(r){let e={};if(typeof r=="object"&&r!==null){let t=r,s=Array.isArray(t.required)?t.required.filter(i=>typeof i=="string"):[];for(let i of s){let o=t.properties?.[i]?.type;e[i]=typeof o=="string"&&o in xt?xt[o]:null}}return JSON.stringify(e,null,2)}var xe=class extends v{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[ee,g`
      :host {
        display: block;
      }
      form {
        display: grid;
        gap: var(--ha-space-2);
        margin-bottom: var(--ha-space-3);
      }
      .row {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-2) var(--ha-space-3);
        align-items: end;
      }
      label {
        display: grid;
        gap: var(--ha-space-1);
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      select,
      textarea,
      button {
        font: inherit;
        color: var(--primary-text-color);
        background: var(--card-background-color);
        border: 1px solid var(--divider-color);
        border-radius: 4px;
        padding: var(--ha-space-1) var(--ha-space-2);
      }
      textarea {
        font-family: monospace;
        font-size: var(--ha-font-size-s);
        min-height: 6em;
        resize: vertical;
      }
      button.apply {
        justify-self: start;
        background: var(--primary-color);
        border-color: var(--primary-color);
        color: #ffffff;
        cursor: pointer;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-1) var(--ha-space-3);
        margin: 0;
      }
      dt {
        color: var(--secondary-text-color);
      }
      dd {
        margin: 0;
        overflow-wrap: anywhere;
      }
      code {
        font-size: var(--ha-font-size-s);
      }
      .alert {
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
        margin-bottom: var(--ha-space-3);
      }
      .halted {
        color: var(--error-color);
        font-weight: var(--ha-font-weight-medium);
      }
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([X(),et()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=s.tools??[],this.client=this.clients[0]?.id??"";let i=this.tools[0];i!==void 0&&this.selectTool(i),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=Zt(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,s=this.tools?.find(i=>i.name===t);s!==void 0&&this.selectTool(s)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let s;try{s=JSON.parse(this.args)}catch{this.error="The arguments are not JSON.";return}this.loading=!0;try{let i=await tt(this.client,this.tool,s);if(t!==this.request)return;this.answer=i,this.error=""}catch(i){t===this.request&&this.fail(i)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:n:this.clients.length===0?a`<p>No MCP client is approved yet, so no call can be foreseen.</p>`:a`
      <p>
        What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now.
        Nothing runs, nothing is asked for and nothing is recorded.
      </p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >Client
            <select @change=${this.onClient}>
              ${this.clients.map(e=>a`<option value=${e.id} ?selected=${e.id===this.client}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >Tool
            <select @change=${this.onTool}>
              ${this.tools.map(e=>a`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >Arguments (JSON)
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">Foresee</button>
      </form>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.loading?a`<p>Asking…</p>`:n} ${this.answer?this.renderAnswer(this.answer):n}
    `}renderAnswer(e){let t;return e.refusal?t="Refused before it runs.":e.filtered?t="Runs; the filter then decides each item, so the rules above say only that the list runs.":e.needs_approval?t="Waits for the owner's approval in this page.":t="Runs.",a`<dl>
      ${e.halted?a`<dt>Kill switch</dt>
            <dd class="halted">Engaged: the call is refused for that alone. Below is what it meets once released.</dd>`:n}
      <dt>Decision</dt>
      <dd>${L(e)}</dd>
      <dt>Outcome</dt>
      <dd>${t}</dd>
      ${e.refusal?a`<dt>Record</dt>
            <dd><code>${e.refusal}</code></dd>`:n}
      ${e.object?a`<dt>Changes</dt>
            <dd><code>${e.object}</code></dd>`:n}
      <dt>Tool</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>Profile</dt>
      <dd>${e.client.profile}</dd>
      <dt>Rules</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",xe);var _t=g`
  :host {
    --primary-color: #009ac7;
    --primary-background-color: #fafafa;
    --card-background-color: #ffffff;
    --secondary-background-color: #e5e5e5;
    --primary-text-color: #141414;
    --secondary-text-color: #5e5e5e;
    --divider-color: rgba(0, 0, 0, 0.12);
    --error-color: #db4437;
    --warning-color: #ffa600;
    --success-color: #43a047;
    --info-color: #039be5;
    --ha-space-1: 4px;
    --ha-space-2: 8px;
    --ha-space-3: 12px;
    --ha-space-4: 16px;
    --ha-space-6: 24px;
    --ha-font-family-body: Roboto, Noto, sans-serif;
    --ha-font-size-s: 12px;
    --ha-font-size-m: 14px;
    --ha-font-size-l: 16px;
    --ha-font-size-xl: 20px;
    --ha-font-weight-medium: 500;
    --ha-card-border-radius: 12px;
  }
  @media (prefers-color-scheme: dark) {
    :host {
      --primary-background-color: #111111;
      --card-background-color: #1c1c1c;
      --secondary-background-color: #282828;
      --primary-text-color: #e1e1e1;
      --secondary-text-color: #9b9b9b;
      --divider-color: rgba(225, 225, 225, 0.12);
    }
  }
`,At=g`
  html {
    color-scheme: light dark;
  }
  body {
    margin: 0;
    background: #fafafa;
  }
  @media (prefers-color-scheme: dark) {
    body {
      background: #111111;
    }
  }
`;var _e=class extends v{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1}static styles=[_t,g`
      :host {
        display: block;
        min-height: 100vh;
        box-sizing: border-box;
        padding: var(--ha-space-4);
        background: var(--primary-background-color);
        color: var(--primary-text-color);
        font-family: var(--ha-font-family-body);
        font-size: var(--ha-font-size-m);
      }
      main {
        max-width: 720px;
        margin: 0 auto;
        display: grid;
        gap: var(--ha-space-4);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-2) var(--ha-space-4);
        margin: 0;
      }
      dt {
        color: var(--secondary-text-color);
      }
      dd {
        margin: 0;
        overflow-wrap: anywhere;
      }
      code {
        font-size: var(--ha-font-size-s);
      }
      .halted {
        color: var(--error-color);
        font-weight: var(--ha-font-weight-medium);
      }
      .running {
        color: var(--success-color);
        font-weight: var(--ha-font-weight-medium);
      }
      button {
        font: inherit;
        color: var(--primary-text-color);
        background: var(--card-background-color);
        border: 1px solid var(--divider-color);
        border-radius: 4px;
        padding: var(--ha-space-1) var(--ha-space-2);
        margin: var(--ha-space-2) var(--ha-space-2) 0 0;
        cursor: pointer;
      }
      button.stop {
        color: var(--error-color);
        border-color: var(--error-color);
      }
      button:disabled {
        cursor: default;
        color: var(--secondary-text-color);
      }
      .alert {
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
      }
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await Je(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await Ge(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}render(){return a`<main @airlock-rules-changed=${()=>{this.load()}}>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card header="Waiting for your approval"><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card header="Applications"><airlock-clients></airlock-clients></airlock-card>
      <airlock-card header="Rules"><airlock-rules></airlock-rules></airlock-card>
      <airlock-card header="Rules in force"><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card header="What if"><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card header="Configuration changes"><airlock-changes></airlock-changes></airlock-card>
      <airlock-card header="Audit log"><airlock-audit></airlock-audit></airlock-card>
    </main>`}renderStatus(e){return a`<airlock-card header="ha-airlock">
      ${e.notices.map(t=>a`<div class="alert" role="alert">${t}</div>`)}
      <dl>
        <dt>State</dt>
        <dd>
          ${e.halted?a`<span class="halted">Halted: every tool call is refused</span>`:a`<span class="running">Running</span>`}
          <div>${this.renderSwitch(e.halted)}</div>
          ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:null}
        </dd>
        <dt>Version</dt>
        <dd>${e.version}</dd>
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?a`<dt>Rules broken</dt>
              <dd class="halted">${e.rules_broken}</dd>`:null}
        <dt>Page</dt>
        <dd><code>${e.bundle_hash}</code></dd>
      </dl>
    </airlock-card>`}renderSwitch(e){return e?a`<button ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?"Press again to release: tools run again":"Release"}
      </button>
      ${this.confirm?a`<button @click=${()=>this.confirm=!1}>Cancel</button>`:null}`:a`<button class="stop" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        Halt all tool calls
      </button>`}};customElements.define("airlock-app",_e);var Ct=At.styleSheet;Ct&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Ct]);document.body.append(document.createElement("airlock-app"));
/*! Bundled license information:

@lit/reactive-element/css-tag.js:
  (**
   * @license
   * Copyright 2019 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

@lit/reactive-element/reactive-element.js:
lit-html/lit-html.js:
lit-element/lit-element.js:
lit-html/directive.js:
lit-html/directives/repeat.js:
  (**
   * @license
   * Copyright 2017 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/is-server.js:
  (**
   * @license
   * Copyright 2022 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/directive-helpers.js:
  (**
   * @license
   * Copyright 2020 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)
*/
