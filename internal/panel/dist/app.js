var F=globalThis,B=F.ShadowRoot&&(F.ShadyCSS===void 0||F.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,ae=Symbol(),Re=new WeakMap,H=class{constructor(e,t,s){if(this._$cssResult$=!0,s!==ae)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(B&&e===void 0){let s=t!==void 0&&t.length===1;s&&(e=Re.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),s&&Re.set(t,e))}return e}toString(){return this.cssText}},Pe=r=>new H(typeof r=="string"?r:r+"",void 0,ae),m=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((s,n,o)=>s+(c=>{if(c._$cssResult$===!0)return c.cssText;if(typeof c=="number")return c;throw Error("Value passed to 'css' function must be a 'css' function result: "+c+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+r[o+1],r[0]);return new H(t,r,ae)},ze=(r,e)=>{if(B)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let s=document.createElement("style"),n=F.litNonce;n!==void 0&&s.setAttribute("nonce",n),s.textContent=t.cssText,r.appendChild(s)}},oe=B?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let s of e.cssRules)t+=s.cssText;return Pe(t)})(r):r;var{is:zt,defineProperty:Nt,getOwnPropertyDescriptor:Lt,getOwnPropertyNames:Dt,getOwnPropertySymbols:Mt,getPrototypeOf:Ht}=Object,V=globalThis,Ne=V.trustedTypes,jt=Ne?Ne.emptyScript:"",Ot=V.reactiveElementPolyfillSupport,j=(r,e)=>r,le={toAttribute(r,e){switch(e){case Boolean:r=r?jt:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},De=(r,e)=>!zt(r,e),Le={attribute:!0,type:String,converter:le,reflect:!1,useDefault:!1,hasChanged:De};Symbol.metadata??=Symbol("metadata"),V.litPropertyMetadata??=new WeakMap;var k=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Le){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let s=Symbol(),n=this.getPropertyDescriptor(e,s,t);n!==void 0&&Nt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,s){let{get:n,set:o}=Lt(this.prototype,e)??{get(){return this[t]},set(c){this[t]=c}};return{get:n,set(c){let u=n?.call(this);o?.call(this,c),this.requestUpdate(e,u,s)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Le}static _$Ei(){if(this.hasOwnProperty(j("elementProperties")))return;let e=Ht(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(j("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(j("properties"))){let t=this.properties,s=[...Dt(t),...Mt(t)];for(let n of s)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[s,n]of t)this.elementProperties.set(s,n)}this._$Eh=new Map;for(let[t,s]of this.elementProperties){let n=this._$Eu(t,s);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let s=new Set(e.flat(1/0).reverse());for(let n of s)t.unshift(oe(n))}else e!==void 0&&t.push(oe(e));return t}static _$Eu(e,t){let s=t.attribute;return s===!1?void 0:typeof s=="string"?s:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let s of t.keys())this.hasOwnProperty(s)&&(e.set(s,this[s]),delete this[s]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return ze(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,s){this._$AK(e,s)}_$ET(e,t){let s=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,s);if(n!==void 0&&s.reflect===!0){let o=(s.converter?.toAttribute!==void 0?s.converter:le).toAttribute(t,s.type);this._$Em=e,o==null?this.removeAttribute(n):this.setAttribute(n,o),this._$Em=null}}_$AK(e,t){let s=this.constructor,n=s._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let o=s.getPropertyOptions(n),c=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:le;this._$Em=n;let u=c.fromAttribute(t,o.type);this[n]=u??this._$Ej?.get(n)??u,this._$Em=null}}requestUpdate(e,t,s,n=!1,o){if(e!==void 0){let c=this.constructor;if(n===!1&&(o=this[e]),s??=c.getPropertyOptions(e),!((s.hasChanged??De)(o,t)||s.useDefault&&s.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(c._$Eu(e,s))))return;this.C(e,t,s)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:s,reflect:n,wrapped:o},c){s&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,c??t??this[e]),o!==!0||c!==void 0)||(this._$AL.has(e)||(this.hasUpdated||s||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,o]of this._$Ep)this[n]=o;this._$Ep=void 0}let s=this.constructor.elementProperties;if(s.size>0)for(let[n,o]of s){let{wrapped:c}=o,u=this[n];c!==!0||this._$AL.has(n)||u===void 0||this.C(n,void 0,o,u)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(s=>s.hostUpdate?.()),this.update(t)):this._$EM()}catch(s){throw e=!1,this._$EM(),s}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};k.elementStyles=[],k.shadowRootOptions={mode:"open"},k[j("elementProperties")]=new Map,k[j("finalized")]=new Map,Ot?.({ReactiveElement:k}),(V.reactiveElementVersions??=[]).push("2.1.2");var de=globalThis,Me=r=>r,Z=de.trustedTypes,He=Z?Z.createPolicy("lit-html",{createHTML:r=>r}):void 0,he="$lit$",x=`lit$${Math.random().toFixed(9).slice(2)}$`,ue="?"+x,Ut=`<${ue}>`,P=document,U=()=>P.createComment(""),q=r=>r===null||typeof r!="object"&&typeof r!="function",pe=Array.isArray,Ie=r=>pe(r)||typeof r?.[Symbol.iterator]=="function",ce=`[ 	
\f\r]`,O=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,je=/-->/g,Oe=/>/g,T=RegExp(`>|${ce}(?:([^\\s"'>=/]+)(${ce}*=${ce}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Ue=/'/g,qe=/"/g,Fe=/^(?:script|style|textarea|title)$/i,fe=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),a=fe(1),ar=fe(2),or=fe(3),A=Symbol.for("lit-noChange"),l=Symbol.for("lit-nothing"),We=new WeakMap,R=P.createTreeWalker(P,129);function Be(r,e){if(!pe(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return He!==void 0?He.createHTML(e):e}var Ve=(r,e)=>{let t=r.length-1,s=[],n,o=e===2?"<svg>":e===3?"<math>":"",c=O;for(let u=0;u<t;u++){let d=r[u],f,b,h=-1,g=0;for(;g<d.length&&(c.lastIndex=g,b=c.exec(d),b!==null);)g=c.lastIndex,c===O?b[1]==="!--"?c=je:b[1]!==void 0?c=Oe:b[2]!==void 0?(Fe.test(b[2])&&(n=RegExp("</"+b[2],"g")),c=T):b[3]!==void 0&&(c=T):c===T?b[0]===">"?(c=n??O,h=-1):b[1]===void 0?h=-2:(h=c.lastIndex-b[2].length,f=b[1],c=b[3]===void 0?T:b[3]==='"'?qe:Ue):c===qe||c===Ue?c=T:c===je||c===Oe?c=O:(c=T,n=void 0);let p=c===T&&r[u+1].startsWith("/>")?" ":"";o+=c===O?d+Ut:h>=0?(s.push(f),d.slice(0,h)+he+d.slice(h)+x+p):d+x+(h===-2?u:p)}return[Be(r,o+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),s]},W=class r{constructor({strings:e,_$litType$:t},s){let n;this.parts=[];let o=0,c=0,u=e.length-1,d=this.parts,[f,b]=Ve(e,t);if(this.el=r.createElement(f,s),R.currentNode=this.el.content,t===2||t===3){let h=this.el.content.firstChild;h.replaceWith(...h.childNodes)}for(;(n=R.nextNode())!==null&&d.length<u;){if(n.nodeType===1){if(n.hasAttributes())for(let h of n.getAttributeNames())if(h.endsWith(he)){let g=b[c++],p=n.getAttribute(h).split(x),$=/([.?@])?(.*)/.exec(g);d.push({type:1,index:o,name:$[2],strings:p,ctor:$[1]==="."?K:$[1]==="?"?G:$[1]==="@"?X:N}),n.removeAttribute(h)}else h.startsWith(x)&&(d.push({type:6,index:o}),n.removeAttribute(h));if(Fe.test(n.tagName)){let h=n.textContent.split(x),g=h.length-1;if(g>0){n.textContent=Z?Z.emptyScript:"";for(let p=0;p<g;p++)n.append(h[p],U()),R.nextNode(),d.push({type:2,index:++o});n.append(h[g],U())}}}else if(n.nodeType===8)if(n.data===ue)d.push({type:2,index:o});else{let h=-1;for(;(h=n.data.indexOf(x,h+1))!==-1;)d.push({type:7,index:o}),h+=x.length-1}o++}}static createElement(e,t){let s=P.createElement("template");return s.innerHTML=e,s}};function z(r,e,t=r,s){if(e===A)return e;let n=s!==void 0?t._$Co?.[s]:t._$Cl,o=q(e)?void 0:e._$litDirective$;return n?.constructor!==o&&(n?._$AO?.(!1),o===void 0?n=void 0:(n=new o(r),n._$AT(r,t,s)),s!==void 0?(t._$Co??=[])[s]=n:t._$Cl=n),n!==void 0&&(e=z(r,n._$AS(r,e.values),n,s)),e}var J=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:s}=this._$AD,n=(e?.creationScope??P).importNode(t,!0);R.currentNode=n;let o=R.nextNode(),c=0,u=0,d=s[0];for(;d!==void 0;){if(c===d.index){let f;d.type===2?f=new L(o,o.nextSibling,this,e):d.type===1?f=new d.ctor(o,d.name,d.strings,this,e):d.type===6&&(f=new Q(o,this,e)),this._$AV.push(f),d=s[++u]}c!==d?.index&&(o=R.nextNode(),c++)}return R.currentNode=P,n}p(e){let t=0;for(let s of this._$AV)s!==void 0&&(s.strings!==void 0?(s._$AI(e,s,t),t+=s.strings.length-2):s._$AI(e[t])),t++}},L=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,s,n){this.type=2,this._$AH=l,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=s,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=z(this,e,t),q(e)?e===l||e==null||e===""?(this._$AH!==l&&this._$AR(),this._$AH=l):e!==this._$AH&&e!==A&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Ie(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==l&&q(this._$AH)?this._$AA.nextSibling.data=e:this.T(P.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:s}=e,n=typeof s=="number"?this._$AC(e):(s.el===void 0&&(s.el=W.createElement(Be(s.h,s.h[0]),this.options)),s);if(this._$AH?._$AD===n)this._$AH.p(t);else{let o=new J(n,this),c=o.u(this.options);o.p(t),this.T(c),this._$AH=o}}_$AC(e){let t=We.get(e.strings);return t===void 0&&We.set(e.strings,t=new W(e)),t}k(e){pe(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,s,n=0;for(let o of e)n===t.length?t.push(s=new r(this.O(U()),this.O(U()),this,this.options)):s=t[n],s._$AI(o),n++;n<t.length&&(this._$AR(s&&s._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let s=Me(e).nextSibling;Me(e).remove(),e=s}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},N=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,s,n,o){this.type=1,this._$AH=l,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=o,s.length>2||s[0]!==""||s[1]!==""?(this._$AH=Array(s.length-1).fill(new String),this.strings=s):this._$AH=l}_$AI(e,t=this,s,n){let o=this.strings,c=!1;if(o===void 0)e=z(this,e,t,0),c=!q(e)||e!==this._$AH&&e!==A,c&&(this._$AH=e);else{let u=e,d,f;for(e=o[0],d=0;d<o.length-1;d++)f=z(this,u[s+d],t,d),f===A&&(f=this._$AH[d]),c||=!q(f)||f!==this._$AH[d],f===l?e=l:e!==l&&(e+=(f??"")+o[d+1]),this._$AH[d]=f}c&&!n&&this.j(e)}j(e){e===l?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},K=class extends N{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===l?void 0:e}},G=class extends N{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==l)}},X=class extends N{constructor(e,t,s,n,o){super(e,t,s,n,o),this.type=5}_$AI(e,t=this){if((e=z(this,e,t,0)??l)===A)return;let s=this._$AH,n=e===l&&s!==l||e.capture!==s.capture||e.once!==s.once||e.passive!==s.passive,o=e!==l&&(s===l||n);n&&this.element.removeEventListener(this.name,this,s),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Q=class{constructor(e,t,s){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=s}get _$AU(){return this._$AM._$AU}_$AI(e){z(this,e)}},Ze={M:he,P:x,A:ue,C:1,L:Ve,R:J,D:Ie,V:z,I:L,H:N,N:G,U:X,B:K,F:Q},qt=de.litHtmlPolyfillSupport;qt?.(W,L),(de.litHtmlVersions??=[]).push("3.3.3");var Je=(r,e,t)=>{let s=t?.renderBefore??e,n=s._$litPart$;if(n===void 0){let o=t?.renderBefore??null;s._$litPart$=n=new L(e.insertBefore(U(),o),o,void 0,t??{})}return n._$AI(r),n};var ge=globalThis,v=class extends k{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Je(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return A}};v._$litElement$=!0,v.finalized=!0,ge.litElementHydrateSupport?.({LitElement:v});var Wt=ge.litElementPolyfillSupport;Wt?.({LitElement:v});(ge.litElementVersions??=[]).push("4.2.2");var Ke={"common.cancel":"Abbrechen","common.sending":"Wird gesendet …","common.approve":"Freigeben","common.deny":"Ablehnen","common.by":"von {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Feld","common.label.application":"Anwendung","common.label.client":"Client","common.label.tool":"Tool","common.label.profile":"Profil","common.label.rules":"Regeln","common.label.area":"Bereich","common.label.entity":"Entität","common.label.waiting_since":"Wartet seit","common.error.status":"Der Server antwortete mit {status}.","app.card.approvals":"Wartet auf Freigabe","app.card.clients":"Anwendungen","app.card.rules":"Regeln","app.card.in_force":"Geltende Regeln","app.card.what_if":"Was wäre, wenn","app.card.changes":"Konfigurationsänderungen","app.card.audit":"Audit-Protokoll","app.label.state":"Zustand","app.label.version":"Version","app.label.rules_broken":"Regeln defekt","app.label.page":"Seite","app.state.halted":"Angehalten: Jeder Tool-Aufruf wird abgelehnt","app.state.running":"Läuft","app.button.halt":"Alle Tool-Aufrufe anhalten","app.button.release":"Fortsetzen","app.button.release_confirm":"Zum Fortsetzen erneut drücken: Tools laufen wieder","cell.no_rule":"keine Regel","cell.raised":"verschärft","cell.stop":"Stopp: {stop}","audit.broken.title":"Das Audit-Protokoll ist nicht intakt.","audit.broken.detail":"{reason}. Die Einträge unten sind die vor dem Bruch.","audit.intact":"Die Kette ist für alle {count} Einträge intakt, und die Datei endet mit der letzten Zeile, die dieser Server geschrieben hat.","audit.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. Argumente werden wie aufgezeichnet angezeigt, nach der Schwärzung, und hier gekürzt; die Datei enthält sie vollständig.","audit.button.reload":"Neu laden","audit.button.newest":"Neueste","audit.button.older":"Ältere Einträge","audit.column.time":"Zeit","audit.column.event":"Ereignis","audit.column.tool":"Tool","audit.column.decision":"Entscheidung","audit.column.result":"Ergebnis","audit.empty":"Noch nichts aufgezeichnet.","audit.empty_older":"Kein älterer Eintrag.","audit.omitted":"{count} ausgelassen","audit.duration":"{ms} ms","changes.done":"Rückgängig gemacht. Das Objekt ist wieder so wie vor der Änderung.","changes.empty":"Über ha-airlock wurde keine Konfiguration geändert.","changes.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. „Nachher“ ist das, was Home Assistant nach der Änderung enthielt, von ha-airlock zurückgelesen. Rückgängig machen schreibt „Vorher“ zurück, und nur, wenn das Objekt noch so ist, wie „Nachher“ es zeigt; das wird beim Drücken geprüft.","changes.title.created":"{what} erstellt","changes.title.deleted":"{what} gelöscht","changes.title.changed":"{what} geändert","changes.not_made":"— nicht ausgeführt: {reason}","changes.undone":"— rückgängig gemacht","changes.details":"Vorher und nachher","changes.column.before":"Vorher","changes.column.after":"Nachher","changes.button.undo":"Rückgängig machen","changes.button.undoing":"Wird rückgängig gemacht …","approvals.done.approved":"Freigegeben. Der Aufruf läuft, wenn die Anwendung ihn wiederholt.","approvals.done.denied":"Abgelehnt. Der Aufruf läuft nicht.","approvals.empty":"Kein Aufruf wartet.","approvals.label.state_now":"Zustand jetzt","approvals.state_unknown":"unbekannt","approvals.verb.creates":"Erstellt","approvals.verb.deletes":"Löscht","approvals.verb.changes":"Ändert","approvals.label.requested_by":"Angefragt von","approvals.label.arguments":"Argumente","approvals.column.now":"Jetzt","approvals.column.after":"Nachher","approvals.note.creation":"Dieses Objekt ist neu: Jeder Wert in der Tabelle wurde von der Anwendung gewählt.","approvals.note.deletion":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.update":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen; die Spalte „Nachher“ ist das, was die Anwendung verlangt. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.summary":"Die fett gedruckte Zeile hat ha-airlock aus den Argumenten geschrieben, nicht die Anwendung. Die Freigabe gilt für genau diesen Aufruf, einmal.","clients.done.approved":"Mit dem Profil {profile} freigegeben. Die Anwendung fährt von selbst fort.","clients.done.denied":"Abgelehnt. Die Anwendung wird darüber informiert.","clients.done.revoked":"Zugriff widerrufen. Die Tokens der Anwendung funktionieren nicht mehr.","clients.waiting.heading":"Wartet auf Freigabe","clients.waiting.empty":"Keine Anwendung wartet.","clients.label.identified_by":"Erkannt an","clients.label.answer_to":"Antwort geht an","clients.loopback":"— eine Adresse auf dem Computer, auf dem die Anwendung läuft. Jedes Programm auf diesem Computer kann sich als diese Anwendung ausgeben.","clients.note.approve_only":"Nur freigeben, wenn dies gerade eben selbst gestartet wurde und der Code oben derselbe ist, den der Browser anzeigt.","clients.profile.choose":"auswählen …","clients.approved.heading":"Freigegeben","clients.approved.empty":"Keine Anwendung ist freigegeben.","clients.label.approved":"Freigegeben","clients.label.last_used":"Zuletzt verwendet","clients.revoke.confirm":"Diesen Zugriff widerrufen? Die Tokens der Anwendung funktionieren sofort nicht mehr.","clients.button.revoke":"Widerrufen","clients.button.revoke_access":"Zugriff widerrufen","rules.summary":"{name} ({id}): {effect} {classes} für {whom}","rules.summary.off":"{summary}, ausgeschaltet","rules.whom.client":"Client {client}","rules.whom.profile":"Profil {profile}","rules.whom.every":"jeden Client","rules.done.applied":"Angewendet: {count} Regeln gelten, im Audit-Protokoll aufgezeichnet.","rules.done.accepted":"Akzeptiert: Die gespeicherten Regeln gelten wieder, und die Annahme ist aufgezeichnet.","rules.done.reset":"Zurückgesetzt: Die einzige Regel ist „{name}“, und das Zurücksetzen ist aufgezeichnet.","rules.preset.not_json":"Der Entwurf ist kein JSON; vor dem Hinzufügen einer Vorlage korrigieren.","rules.preset.no_list":"Der Entwurf enthält keine Liste von Regeln; vor dem Hinzufügen einer Vorlage korrigieren.","rules.preset.added":"„{name}“ ist dem Entwurf hinzugefügt. Den Entwurf prüfen, um zu sehen, was er ändert, und dann anwenden.","rules.broken.title":"Jeder Tool-Aufruf wird abgelehnt.","rules.broken.acceptable":"Unten stehen die gespeicherten Regeln, wie sie gelten würden. Nur akzeptieren, wenn bekannt ist, wer sie geändert hat und warum.","rules.button.accept":"Diese Regeln akzeptieren","rules.button.accept_confirm":"Zum Akzeptieren erneut drücken: Diese Regeln entscheiden jeden Aufruf","rules.broken.unusable":"Die gespeicherte Datei ist nicht verwendbar und kann daher nicht akzeptiert werden. Sie lautet:","rules.button.reset":"Auf „{name}“ zurücksetzen","rules.button.reset_confirm":"Zum Zurücksetzen erneut drücken: Nur „{name}“ bleibt","rules.in_force":"{count} Regeln gelten. Sie entscheiden jeden Tool-Aufruf, mit der strengsten zutreffenden Wirkung; ein Aufruf, auf den keine Regel zutrifft, wird abgelehnt, und eine Liste lässt weg, was keine Regel erlaubt. Eine Konfigurationsänderung wartet immer auf Freigabe.","rules.label.draft":"Entwurf (die Regeln als JSON)","rules.button.check":"Prüfen","rules.button.apply":"Anwenden","rules.button.apply_confirm":"Zum Anwenden erneut drücken: Dies lockert die Regeln","rules.button.discard":"Entwurf verwerfen","rules.button.reread":"Regeln neu lesen","rules.note.apply":"Anwenden wird angeboten, sobald der Entwurf geprüft ist, und nur für den geprüften Text. Hash der geltenden Regeln:","rules.invalid":"Der Entwurf kann nicht angewendet werden: {error}","rules.checked.heading":"Was der Entwurf ändert","rules.checked.edited":"Der Entwurf wurde nach der Prüfung bearbeitet. Erneut prüfen.","rules.checked.stale":"Die geltenden Regeln haben sich geändert, seit diese Seite sie gelesen hat. Den Entwurf verwerfen oder kopieren und von den geltenden Regeln ausgehen.","rules.checked.loosens":"Dieser Entwurf lockert die Regeln: Er lässt Aufrufe laufen, die jetzt abgelehnt werden oder warten.","rules.checked.none":"Keine Regel ändert sich.","rules.checked.added":"Hinzugefügt:","rules.checked.removed":"Entfernt:","rules.checked.changed":"Geändert:","rules.checked.line_loosens":"— lockert","rules.effects.unread":"Was er für jede Entität ändert, konnte nicht gelesen werden: Home Assistant war nicht lesbar: {reason}. Die Regeln oben werden trotzdem verglichen.","rules.effects.none":"Für die freigegebenen Anwendungen wird keine Entität anders entschieden.","rules.effects.some":"Für die freigegebenen Anwendungen werden diese Entitäten anders entschieden:","rules.effects.column.class":"Klasse","rules.effects.column.from":"Von","rules.effects.column.to":"Zu","rules.effects.column.entities":"Entitäten","rules.effects.more":"{count}: {examples} und {more} weitere","rules.effects.note":"Tools, die keine Entität nennen, werden nur anhand der Regeln oben verglichen.","rules.presets.heading":"Vorlagen","rules.presets.note":"Eine Vorlage wird dem Entwurf hinzugefügt; den Entwurf prüfen und anwenden, damit sie gilt.","rules.presets.add":"Zum Entwurf hinzufügen","in_force.no_client":"Noch ist kein MCP-Client freigegeben, daher gelten für keinen Regeln.","in_force.label.domain":"Domain","in_force.placeholder.area":"Bereichs-ID","in_force.placeholder.domain":"Domain","in_force.button.show":"Anzeigen","in_force.loading":"Wird geladen …","in_force.label.list_tools":"Listen-Tools","in_force.no_entity":"Keine Entität trifft zu.","in_force.label.in_registry":"Registriert","in_force.yes":"ja","in_force.no":"nein","in_force.label.devices":"Geräte","in_force.label.floor":"Etage","in_force.label.labels":"Labels","in_force.label.device_class":"Geräteklasse","in_force.label.integration":"Integration","in_force.label.entity_category":"Entitätskategorie","in_force.no_rule":"Keine Regel trifft zu.","what_if.no_client":"Noch ist kein MCP-Client freigegeben, daher lässt sich kein Aufruf durchspielen.","what_if.intro":"Was ha-airlock mit einem Aufruf tun würde, nach den geltenden Regeln und Home Assistant, wie es jetzt ist. Nichts läuft, nichts wird angefragt und nichts wird aufgezeichnet.","what_if.label.arguments":"Argumente (JSON)","what_if.button.foresee":"Durchspielen","what_if.not_json":"Die Argumente sind kein JSON.","what_if.asking":"Wird abgefragt …","what_if.outcome.refused":"Abgelehnt, bevor er läuft.","what_if.outcome.filtered":"Läuft; danach entscheidet der Filter jedes Element, die Regeln oben sagen also nur, dass die Liste läuft.","what_if.outcome.approval":"Wartet auf die Freigabe durch den Besitzer auf dieser Seite.","what_if.outcome.runs":"Läuft.","what_if.label.kill_switch":"Not-Aus","what_if.halted":"Aktiv: Der Aufruf wird allein deshalb abgelehnt. Unten steht, worauf er trifft, sobald fortgesetzt wird.","what_if.label.decision":"Entscheidung","what_if.label.outcome":"Ergebnis","what_if.label.record":"Eintrag","what_if.label.changes":"Ändert"};var Ge={"common.cancel":"Cancel","common.sending":"Sending …","common.approve":"Approve","common.deny":"Deny","common.by":"by {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Field","common.label.application":"Application","common.label.client":"Client","common.label.tool":"Tool","common.label.profile":"Profile","common.label.rules":"Rules","common.label.area":"Area","common.label.entity":"Entity","common.label.waiting_since":"Waiting since","common.error.status":"The server answered {status}.","app.card.approvals":"Waiting for your approval","app.card.clients":"Applications","app.card.rules":"Rules","app.card.in_force":"Rules in force","app.card.what_if":"What if","app.card.changes":"Configuration changes","app.card.audit":"Audit log","app.label.state":"State","app.label.version":"Version","app.label.rules_broken":"Rules broken","app.label.page":"Page","app.state.halted":"Halted: every tool call is refused","app.state.running":"Running","app.button.halt":"Halt all tool calls","app.button.release":"Release","app.button.release_confirm":"Press again to release: tools run again","cell.no_rule":"no rule","cell.raised":"raised","cell.stop":"stop: {stop}","audit.broken.title":"The audit log is not intact.","audit.broken.detail":"{reason}. The records below are the ones before the break.","audit.intact":"The chain holds for all {count} records, and the file ends with the last line this server wrote.","audit.note":"Times are shown in this browser's time zone; point at one to see it in UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in full.","audit.button.reload":"Reload","audit.button.newest":"Newest","audit.button.older":"Older records","audit.column.time":"Time","audit.column.event":"Event","audit.column.tool":"Tool","audit.column.decision":"Decision","audit.column.result":"Result","audit.empty":"Nothing is recorded yet.","audit.empty_older":"No older record.","audit.omitted":"{count} omitted","audit.duration":"{ms} ms","changes.done":"Undone. The object is as it was before the change.","changes.empty":"No configuration was changed through ha-airlock.","changes.note":`Times are shown in this browser's time zone; point at one to see it in UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.`,"changes.title.created":"Created {what}","changes.title.deleted":"Deleted {what}","changes.title.changed":"Changed {what}","changes.not_made":"— not made: {reason}","changes.undone":"— undone","changes.details":"Before and after","changes.column.before":"Before","changes.column.after":"After","changes.button.undo":"Undo","changes.button.undoing":"Undoing …","approvals.done.approved":"Approved. The call runs when the application repeats it.","approvals.done.denied":"Denied. The call does not run.","approvals.empty":"No call is waiting.","approvals.label.state_now":"State now","approvals.state_unknown":"not known","approvals.verb.creates":"Creates","approvals.verb.deletes":"Deletes","approvals.verb.changes":"Changes","approvals.label.requested_by":"Requested by","approvals.label.arguments":"Arguments","approvals.column.now":"Now","approvals.column.after":"After","approvals.note.creation":"This object is new: every value in the table was chosen by the application.","approvals.note.deletion":'The column "Now" was read from Home Assistant by ha-airlock. If the object changes before the call runs, the approval does not apply.',"approvals.note.update":'The column "Now" was read from Home Assistant by ha-airlock; the column "After" is what the application asks for. If the object changes before the call runs, the approval does not apply.',"approvals.note.summary":"The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for exactly this call, once.","clients.done.approved":"Approved with the profile {profile}. The application continues on its own.","clients.done.denied":"Denied. The application is told so.","clients.done.revoked":"Access revoked. The application's tokens no longer work.","clients.waiting.heading":"Waiting for your approval","clients.waiting.empty":"No application is waiting.","clients.label.identified_by":"Identified by","clients.label.answer_to":"Answer goes to","clients.loopback":"— an address on the computer running the application. Any program on that computer can claim to be this application.","clients.note.approve_only":"Approve only if you started this yourself just now and the code above is the one your browser shows.","clients.profile.choose":"choose …","clients.approved.heading":"Approved","clients.approved.empty":"No application is approved.","clients.label.approved":"Approved","clients.label.last_used":"Last used","clients.revoke.confirm":"Revoke this access? The application's tokens stop working at once.","clients.button.revoke":"Revoke","clients.button.revoke_access":"Revoke access","rules.summary":"{name} ({id}): {effect} {classes} for {whom}","rules.summary.off":"{summary}, switched off","rules.whom.client":"client {client}","rules.whom.profile":"profile {profile}","rules.whom.every":"every client","rules.done.applied":"Applied: {count} rules are in force, recorded in the audit log.","rules.done.accepted":"Accepted: the stored rules are in force again, and your acceptance is recorded.","rules.done.reset":'Reset: the only rule is "{name}", and the reset is recorded.',"rules.preset.not_json":"The draft is not JSON; correct it before adding a preset.","rules.preset.no_list":"The draft holds no list of rules; correct it before adding a preset.","rules.preset.added":'"{name}" is added to the draft. Check it to see what it changes, then apply it.',"rules.broken.title":"Every tool call is refused.","rules.broken.acceptable":"Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.","rules.button.accept":"Accept these rules","rules.button.accept_confirm":"Press again to accept: these rules decide every call","rules.broken.unusable":"The stored file cannot be used, so it cannot be accepted. It reads:","rules.button.reset":'Reset to "{name}"',"rules.button.reset_confirm":'Press again to reset: only "{name}" stays',"rules.in_force":"{count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits for approval.","rules.label.draft":"Draft (the rules as JSON)","rules.button.check":"Check","rules.button.apply":"Apply","rules.button.apply_confirm":"Press again to apply: this loosens the rules","rules.button.discard":"Discard the draft","rules.button.reread":"Read the rules again","rules.note.apply":"Apply is offered once the draft is checked, and only for the text that was checked. Hash of the rules in force:","rules.invalid":"The draft cannot be applied: {error}","rules.checked.heading":"What the draft changes","rules.checked.edited":"The draft was edited after the check. Check it again.","rules.checked.stale":"The rules in force changed since this page read them. Discard the draft or copy it, and start from the rules in force.","rules.checked.loosens":"This draft loosens the rules: it lets calls run that are refused or wait now.","rules.checked.none":"No rule changes.","rules.checked.added":"Added:","rules.checked.removed":"Removed:","rules.checked.changed":"Changed:","rules.checked.line_loosens":"— loosens","rules.effects.unread":"What it changes for each entity could not be read: Home Assistant could not be read: {reason}. The rules above are compared all the same.","rules.effects.none":"For the approved applications, no entity is decided otherwise.","rules.effects.some":"For the approved applications, these entities are decided otherwise:","rules.effects.column.class":"Class","rules.effects.column.from":"From","rules.effects.column.to":"To","rules.effects.column.entities":"Entities","rules.effects.more":"{count}: {examples} and {more} more","rules.effects.note":"Tools that name no entity are compared by the rules above only.","rules.presets.heading":"Presets","rules.presets.note":"A preset is added to the draft; check the draft and apply it to put it in force.","rules.presets.add":"Add to the draft","in_force.no_client":"No MCP client is approved yet, so no rules apply to one.","in_force.label.domain":"Domain","in_force.placeholder.area":"area id","in_force.placeholder.domain":"domain","in_force.button.show":"Show","in_force.loading":"Loading …","in_force.label.list_tools":"List tools","in_force.no_entity":"No entity matches.","in_force.label.in_registry":"In registry","in_force.yes":"yes","in_force.no":"no","in_force.label.devices":"Devices","in_force.label.floor":"Floor","in_force.label.labels":"Labels","in_force.label.device_class":"Device class","in_force.label.integration":"Integration","in_force.label.entity_category":"Entity category","in_force.no_rule":"No rule matches.","what_if.no_client":"No MCP client is approved yet, so no call can be foreseen.","what_if.intro":"What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now. Nothing runs, nothing is asked for and nothing is recorded.","what_if.label.arguments":"Arguments (JSON)","what_if.button.foresee":"Foresee","what_if.not_json":"The arguments are not JSON.","what_if.asking":"Asking …","what_if.outcome.refused":"Refused before it runs.","what_if.outcome.filtered":"Runs; the filter then decides each item, so the rules above say only that the list runs.","what_if.outcome.approval":"Waits for the owner's approval in this page.","what_if.outcome.runs":"Runs.","what_if.label.kill_switch":"Kill switch","what_if.halted":"Engaged: the call is refused for that alone. Below is what it meets once released.","what_if.label.decision":"Decision","what_if.label.outcome":"Outcome","what_if.label.record":"Record","what_if.label.changes":"Changes"};var Xe=(document.documentElement.lang||"").toLowerCase().split("-")[0]==="de"?"de":"en",It=Xe==="de"?Ke:Ge;function i(r,e){let t=It[r];return e===void 0?t:t.replace(/\{(\w+)\}/g,(s,n)=>Object.hasOwn(e,n)?String(e[n]):s)}var Ft=new Intl.DateTimeFormat(Xe,{dateStyle:"medium",timeStyle:"medium"});function E(r){let e=new Date(r);return r===""||Number.isNaN(e.getTime())?r:Ft.format(e)}function C(r){return r===""?"":r.replace("T"," ").replace(/(\.\d+)?Z$/,"")+" UTC"}var Bt=document.querySelector('meta[name="airlock-token"]'),Qe=Bt?.content??"",me=class extends Error{status;constructor(e,t){super(t),this.status=e}};function y(r){return Ye(r,{headers:{"X-Airlock-Token":Qe,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function w(r,e){return Ye(r,{method:"POST",headers:{"X-Airlock-Token":Qe,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function Ye(r,e){let t=await fetch(r,e);if(!t.ok){let s=i("common.error.status",{status:t.status});try{let n=await t.json();typeof n.error=="string"&&n.error!==""&&(s=n.error)}catch{}throw new me(t.status,s)}return await t.json()}var et=()=>y("api/v1/status"),Y=["read","control","configure:entity","configure:helper"],ve=()=>y("api/v1/clients");async function ee(){let r=await ve(),e=[];for(let t of r.clients??[])e.some(s=>s.id===t.id&&s.profile===t.profile)||e.push(t);return e.sort((t,s)=>t.id===s.id?t.profile.localeCompare(s.profile):t.id<s.id?-1:1),{clients:e}}var tt=()=>y("api/v1/clients/waiting");function rt(r,e,t){return w("api/v1/clients/decide",{code:r,approve:e,profile:t})}function st(r){return w("api/v1/halt",{engage:r})}function it(r){return w("api/v1/clients/revoke",{grant:r})}function nt(r,e,t){let s=new URLSearchParams({client:r});return e!==""&&s.set("area",e),t!==""&&s.set("domain",t),y(`api/v1/in-force?${s.toString()}`)}function at(r,e){let t=new URLSearchParams({entity:r,client:e});return y(`api/v1/explain?${t.toString()}`)}var ot=()=>y("api/v1/tools");function lt(r,e,t){return w("api/v1/what-if",{client:r,tool:e,arguments:t})}function ct(r){return y(r>0?`api/v1/audit?before=${r}`:"api/v1/audit")}var dt=()=>y("api/v1/changes");function ht(r){return w("api/v1/changes/undo",{id:r})}var ut=()=>y("api/v1/approvals");function pt(r,e){return w("api/v1/approvals/decide",{id:r,approve:e})}var ft=()=>y("api/v1/rules");function gt(r,e){return w("api/v1/rules/check",{base:r,rules:e})}function mt(r,e,t){return w("api/v1/rules",{base:r,rules:e,shown:t})}function vt(r){return w("api/v1/rules/accept",{shown:r})}function bt(){return w("api/v1/rules/reset",{})}var $t=()=>y("api/v1/presets");var Vt=1e4;function Zt(r){return r<60?i("common.age.seconds",{s:r}):i("common.age.minutes",{m:Math.floor(r/60),s:r%60})}function Jt(r){return r.change?r.change.creation?i("approvals.verb.creates"):i(r.change.deletion?"approvals.verb.deletes":"approvals.verb.changes"):""}var be=class extends v{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Vt)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await ut();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await pt(e,t),this.message=t?i("approvals.done.approved"):i("approvals.done.denied"),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.busy="",await this.load()}}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderList(this.waiting):l}
    `}renderList(e){return e.length===0?a`<p>${i("approvals.empty")}</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return a`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(s=>a`<dt>${i("common.label.entity")}</dt>
              <dd>${s.id}${s.name?` — ${s.name}`:""}</dd>
              <dt>${i("approvals.label.state_now")}</dt>
              <dd>${s.known?s.state:i("approvals.state_unknown")}</dd>`)}
        ${t?a`<dt>${Jt(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:l}
        <dt>${i("approvals.label.requested_by")}</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>${i("common.label.tool")}</dt>
        <dd>${e.tool}</dd>
        <dt>${i("approvals.label.arguments")}</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>${i("common.label.waiting_since")}</dt>
        <dd>${Zt(e.waiting_seconds)}</dd>
      </dl>
      ${t?a`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${i("common.column.field")}</th>
                    <th>${t.creation?"—":i("approvals.column.now")}</th>
                    <th>${t.deletion?"—":i("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(s=>this.renderRow(s))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${i(t.creation?"approvals.note.creation":t.deletion?"approvals.note.deletion":"approvals.note.update")}
              ${t.note??""}
            </p>`:l}
      <p class="note">${i("approvals.note.summary")}</p>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!0)}}>
        ${this.busy===e.id?i("common.sending"):i("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!1)}}>${i("common.deny")}</button>
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-approvals",be);var yt=400;function Kt(r){if(r==null)return"";let e=JSON.stringify(r),t=Array.from(e);return t.length>yt?`${t.slice(0,yt).join("")} …`:e}var $e=class extends v{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let s=await ct(e);if(t!==this.request)return;this.page=s,this.from=e,this.error=""}catch(s){t===this.request&&(this.error=s instanceof Error?s.message:String(s))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${e?this.renderPage(e):l}
    `}renderPage(e){return a`
      ${e.broken?a`<div class="alert" role="alert">
            <strong>${i("audit.broken.title")}</strong> ${i("audit.broken.detail",{reason:e.broken})}
          </div>`:a`<p class="ok">
            ${i("audit.intact",{count:e.verified})}
          </p>`}
      <p class="note">${i("audit.note")}</p>
      <div class="nav">
        <button ?disabled=${this.loading} @click=${()=>{this.load(0)}}>
          ${this.from===0?i("audit.button.reload"):i("audit.button.newest")}
        </button>
        <button ?disabled=${this.loading||e.older===0} @click=${()=>{this.load(e.older)}}>
          ${i("audit.button.older")}
        </button>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>${i("audit.column.time")}</th>
              <th>${i("audit.column.event")}</th>
              <th>${i("common.label.application")}</th>
              <th>${i("audit.column.tool")}</th>
              <th>${i("audit.column.decision")}</th>
              <th>${i("audit.column.result")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.records.length===0?a`<tr>
                  <td colspan="7">${this.from===0?i("audit.empty"):i("audit.empty_older")}</td>
                </tr>`:e.records.map(t=>this.renderRecord(t))}
          </tbody>
        </table>
      </div>
    `}renderRecord(e){let t=Kt(e.arguments),s=e.rules??[];return a`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap" title=${C(e.time)}>${E(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?a`<br /><small>${i("common.by",{name:e.approver})}</small>`:l}</td>
      <td>${e.tool??""}${t?a`<br /><code>${t}</code>`:l}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${i("audit.omitted",{count:e.omitted})}`:""}
        ${s.length>0?a`<br /><small>${s.join(", ")}</small>`:l}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?a`<br /><small>${i("audit.duration",{ms:e.duration_ms})}</small>`:l}
      </td>
    </tr>`}};customElements.define("airlock-audit",$e);var ye=class extends v{static properties={header:{}};constructor(){super(),this.header=""}static styles=m`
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",ye);function Gt(r){let e=r.change,t=`${e.kind}${e.object?` ${e.object}`:""}`;return e.creation?i("changes.title.created",{what:t}):i(e.deletion?"changes.title.deleted":"changes.title.changed",{what:t})}var we=class extends v{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await dt();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await ht(e),this.message=i("changes.done"),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.made?this.renderList(this.made):l}
    `}renderList(e){return e.length===0?a`<p>${i("changes.empty")}</p>`:a`
      <p class="note">${i("changes.note")}</p>
      ${e.map(t=>this.renderChange(t))}
    `}renderChange(e){let t=e.change;return a`<section>
      <p>
        <strong>${Gt(e)}</strong>
        ${e.failed?a`<span class="warn">${i("changes.not_made",{reason:e.failed})}</span>`:e.undone?a`${i("changes.undone")} <span title=${C(e.undone.time)}>${E(e.undone.time)}</span>
                <small>${i("common.by",{name:e.undone.by})}</small>`:l}
        <br /><small
          ><span title=${C(e.time)}>${E(e.time)}</span> ·
          ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
        >
      </p>
      <details>
        <summary>${i("changes.details")}</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>${i("common.column.field")}</th>
                <th>${i("changes.column.before")}</th>
                <th>${i("changes.column.after")}</th>
              </tr>
            </thead>
            <tbody>
              ${t.rows.map(s=>this.renderRow(s))}
            </tbody>
          </table>
        </div>
      </details>
      ${e.undoable?a`<button ?disabled=${this.busy!==""} @click=${()=>{this.undo(e.id)}}>
            ${this.busy===e.id?i("changes.button.undoing"):i("changes.button.undo")}
          </button>`:l}
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-changes",we);var wt={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},_t=r=>(...e)=>({_$litDirective$:r,values:e}),te=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,s){this._$Ct=e,this._$AM=t,this._$Ci=s}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Xt}=Ze,kt=r=>r;var xt=()=>document.createComment(""),D=(r,e,t)=>{let s=r._$AA.parentNode,n=e===void 0?r._$AB:e._$AA;if(t===void 0){let o=s.insertBefore(xt(),n),c=s.insertBefore(xt(),n);t=new Xt(o,c,r,r.options)}else{let o=t._$AB.nextSibling,c=t._$AM,u=c!==r;if(u){let d;t._$AQ?.(r),t._$AM=r,t._$AP!==void 0&&(d=r._$AU)!==c._$AU&&t._$AP(d)}if(o!==n||u){let d=t._$AA;for(;d!==o;){let f=kt(d).nextSibling;kt(s).insertBefore(d,n),d=f}}}return t},S=(r,e,t=r)=>(r._$AI(e,t),r),Qt={},At=(r,e=Qt)=>r._$AH=e,Et=r=>r._$AH,re=r=>{r._$AR(),r._$AA.remove()};var Ct=(r,e,t)=>{let s=new Map;for(let n=e;n<=t;n++)s.set(r[n],n);return s},_e=_t(class extends te{constructor(r){if(super(r),r.type!==wt.CHILD)throw Error("repeat() can only be used in text expressions")}dt(r,e,t){let s;t===void 0?t=e:e!==void 0&&(s=e);let n=[],o=[],c=0;for(let u of r)n[c]=s?s(u,c):c,o[c]=t(u,c),c++;return{values:o,keys:n}}render(r,e,t){return this.dt(r,e,t).values}update(r,[e,t,s]){let n=Et(r),{values:o,keys:c}=this.dt(e,t,s);if(!Array.isArray(n))return this.ut=c,o;let u=this.ut??=[],d=[],f,b,h=0,g=n.length-1,p=0,$=o.length-1;for(;h<=g&&p<=$;)if(n[h]===null)h++;else if(n[g]===null)g--;else if(u[h]===c[p])d[p]=S(n[h],o[p]),h++,p++;else if(u[g]===c[$])d[$]=S(n[g],o[$]),g--,$--;else if(u[h]===c[$])d[$]=S(n[h],o[$]),D(r,d[$+1],n[h]),h++,$--;else if(u[g]===c[p])d[p]=S(n[g],o[p]),D(r,n[h],n[g]),g--,p++;else if(f===void 0&&(f=Ct(c,p,$),b=Ct(u,h,g)),f.has(u[h]))if(f.has(u[g])){let _=b.get(c[p]),ne=_!==void 0?n[_]:null;if(ne===null){let Te=D(r,n[h]);S(Te,o[p]),d[p]=Te}else d[p]=S(ne,o[p]),D(r,n[h],ne),n[_]=null;p++}else re(n[g]),g--;else re(n[h]),h++;for(;p<=$;){let _=D(r,d[$+1]);S(_,o[p]),d[p++]=_}for(;h<=g;){let _=n[h++];_!==null&&re(_)}return this.ut=c,At(r,d),A}});var Yt=1e4;function er(r){return r<60?i("common.age.seconds",{s:r}):i("common.age.minutes",{m:Math.floor(r/60),s:r%60})}var ke=class extends v{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Yt)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([tt(),ve()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=s.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let s=t?this.chosen[e]??"":"";this.press(e,async()=>(await rt(e,t,s),t?i("clients.done.approved",{profile:s}):i("clients.done.denied")))}revoke(e){this.press(e,async()=>(await it(e),i("clients.done.revoked")))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderWaiting(this.waiting):l}
      ${this.approved?this.renderApproved(this.approved):l}
    `}renderWaiting(e){return a`<h3>${i("clients.waiting.heading")}</h3>
      ${e.length===0?a`<p>${i("clients.waiting.empty")}</p>`:_e(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return a`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>${i("common.label.application")}</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>${i("clients.label.identified_by")}</dt>
        <dd>${e.client_host}</dd>
        <dt>${i("clients.label.answer_to")}</dt>
        <dd>
          ${e.redirect_host}${e.loopback?a` <span class="warn">${i("clients.loopback")}</span>`:l}
        </dd>
        <dt>${i("common.label.waiting_since")}</dt>
        <dd>${er(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">${i("clients.note.approve_only")}</p>
      <label
        >${i("common.label.profile")}
        <select @change=${s=>this.onProfile(e.code,s)}>
          <option value="" ?selected=${t===""}>${i("clients.profile.choose")}</option>
          ${this.profiles.map(s=>a`<option value=${s} ?selected=${s===t}>${s}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?i("common.sending"):i("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>${i("common.deny")}</button>
    </section>`}renderApproved(e){return a`<h3>${i("clients.approved.heading")}</h3>
      ${e.length===0?a`<p>${i("clients.approved.empty")}</p>`:_e(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return a`<section>
      <dl>
        <dt>${i("common.label.application")}</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>${i("common.label.profile")}</dt>
        <dd>${e.profile}</dd>
        <dt>${i("clients.label.approved")}</dt>
        <dd title=${C(e.created)}>${E(e.created)}</dd>
        <dt>${i("clients.label.last_used")}</dt>
        <dd title=${C(e.last_used)}>${E(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?a`<p>${i("clients.revoke.confirm")}</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?i("common.sending"):i("clients.button.revoke")}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>${i("common.cancel")}</button>`:a`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>${i("clients.button.revoke_access")}</button>`}
    </section>`}};customElements.define("airlock-clients",ke);var se=m`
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
`;function M(r){let e=r.effect==="allow"||r.effect==="ask"||r.effect==="deny",t=r.rules??[];return a`${r.effect?a`<span class="chip ${e?r.effect:""}">${r.effect}</span>`:l}${r.no_match?a`<span class="marker">${i("cell.no_rule")}</span>`:l}${r.raised?a`<span class="marker">${i("cell.raised")}</span>`:l}
    ${r.stop?a`<span class="rules">${i("cell.stop",{stop:r.stop})}</span>`:t.length>0?a`<span class="rules">${t.join(", ")}</span>`:l}`}var xe=class extends v{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[se,m`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await ee();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let s=this.clients[0];s!==void 0&&(this.client=s.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await nt(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,s=this.client;this.explain=void 0;try{let n=await at(e,s);if(t!==this.request)return;this.explain=n,this.error=""}catch(n){t===this.request&&this.fail(n)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?a`<p>${i("in_force.no_client")}</p>`:a`
      <form @submit=${this.onSubmit}>
        <label
          >${i("common.label.client")}
          <select @change=${this.onClient}>
            ${this.clients.map(e=>a`<option value=${e.id} ?selected=${e.id===this.client}>
                  ${e.name||e.id} (${e.profile})
                </option>`)}
          </select>
        </label>
        <label
          >${i("common.label.area")}
          <input name="area" .value=${this.area} placeholder=${i("in_force.placeholder.area")} autocomplete="off" />
        </label>
        <label
          >${i("in_force.label.domain")}
          <input name="domain" .value=${this.domain} placeholder=${i("in_force.placeholder.domain")} autocomplete="off" />
        </label>
        <button class="apply" type="submit">${i("in_force.button.show")}</button>
      </form>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?a`<p>${i("in_force.loading")}</p>`:l}
      ${this.inForce?this.renderInForce(this.inForce):l}
      ${this.explain?this.renderExplain(this.explain):l}
    `}renderInForce(e){let t=e.rows??[],s=this.explain?.row.entity_id;return a`
      <dl class="meta">
        <dt>${i("common.label.rules")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>${i("common.label.profile")}</dt>
        <dd>${e.client.profile}</dd>
        <dt>${i("in_force.label.list_tools")}</dt>
        <dd>${M(e.list_runs)}</dd>
      </dl>
      ${t.length===0?a`<p>${i("in_force.no_entity")}</p>`:a`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${i("common.label.entity")}</th>
                  <th>${i("common.label.area")}</th>
                  ${Y.map(n=>a`<th>${n}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(n=>this.renderRow(n,n.entity_id===s))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return a`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||a`<span class="absent">—</span>`}</td>
      ${Y.map(n=>{let o=e.classes[n];return a`<td>
          ${o?M(o):a`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,s=n=>(n??[]).length>0?(n??[]).join(", "):"—";return a`<section class="explain">
      <h3>${t.entity_id}</h3>
      <dl class="meta">
        <dt>${i("in_force.label.in_registry")}</dt>
        <dd>${t.in_registry?i("in_force.yes"):i("in_force.no")}</dd>
        <dt>${i("in_force.label.devices")}</dt>
        <dd>${s(t.devices)}</dd>
        <dt>${i("common.label.area")}</dt>
        <dd>${t.area||"—"}</dd>
        <dt>${i("in_force.label.floor")}</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>${i("in_force.label.labels")}</dt>
        <dd>${s(t.labels)}</dd>
        <dt>${i("in_force.label.device_class")}</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>${i("in_force.label.integration")}</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>${i("in_force.label.entity_category")}</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${Y.map(n=>{let o=e.row.classes[n];if(o===void 0)return l;let c=e.matches[n]??[];return a`<h4>${n}: ${M(o)}</h4>
          ${c.length===0?a`<p class="absent">${i("in_force.no_rule")}</p>`:a`<ul>
                ${c.map(u=>a`<li><code>${u.rule}</code>: ${u.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",xe);var Ae="Read everything";function I(r){return r instanceof Error?r.message:String(r)}function ie(r){let e=r.clients.client?i("rules.whom.client",{client:r.clients.client}):r.clients.profile?i("rules.whom.profile",{profile:r.clients.profile}):i("rules.whom.every"),t=i("rules.summary",{name:r.name,id:r.id,effect:r.effect,classes:r.classes.join(", "),whom:e});return r.enabled?t:i("rules.summary.off",{summary:t})}var Ee=class extends v{static properties={set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets()}async load(e){try{let t=await ft();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=I(t)}}async loadPresets(){try{this.presets=(await $t()).presets}catch(e){this.error=I(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await gt(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=I(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply";return}this.busy=!0,this.confirm="";try{let t=await mt(this.set.hash,this.checkedText,e.shown);this.message=i("rules.done.applied",{count:t.count}),this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=I(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||!this.set)){if(this.confirm!==e){this.confirm=e;return}this.busy=!0,this.confirm="";try{e==="accept"?(await vt(this.set.hash),this.message=i("rules.done.accepted")):(await bt(),this.message=i("rules.done.reset",{name:Ae})),this.failure="",this.changed()}catch(t){this.failure=I(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure=i("rules.preset.not_json");return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure=i("rules.preset.no_list");return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=i("rules.preset.added",{name:e.name})}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):l}
    `}renderBroken(e){return a`
      <div class="alert" role="alert"><strong>${i("rules.broken.title")}</strong> ${e.broken}</div>
      ${e.acceptable?a`<p>${i("rules.broken.acceptable")}</p>
            <pre>${e.text}</pre>
            <button ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?i("rules.button.accept_confirm"):i("rules.button.accept")}
            </button>`:e.text?a`<p>${i("rules.broken.unusable")}</p>
              <pre>${e.text}</pre>`:l}
      <button class="stop" ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?i("rules.button.reset_confirm",{name:Ae}):i("rules.button.reset",{name:Ae})}
      </button>
      ${this.confirm?a`<button @click=${()=>this.confirm=""}>${i("common.cancel")}</button>`:l}
    `}renderEditor(e){let t=this.draft!==e.text;return a`
      <p>${i("rules.in_force",{count:e.count})}</p>
      <label for="draft" class="note">${i("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>
      <div>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>${i("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens?"stop":""}
          ?disabled=${this.busy||!this.applicable()}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?i("rules.button.apply_confirm"):i("rules.button.apply")}
        </button>
        ${this.confirm?a`<button @click=${()=>this.confirm=""}>${i("common.cancel")}</button>`:l}
        <button ?disabled=${this.busy} @click=${()=>{this.load(!0)}}>
          ${t?i("rules.button.discard"):i("rules.button.reread")}
        </button>
      </div>
      <p class="note">
        ${i("rules.note.apply")}
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):l} ${this.renderPresets()}
    `}renderChecked(e){if(!e.valid)return a`<div class="alert" role="alert">${i("rules.invalid",{error:e.error??""})}</div>`;let t=e.rules,s=t.added.length+t.removed.length+t.changed.length===0;return a`
      <h3>${i("rules.checked.heading")}</h3>
      ${this.checkedText!==this.draft?a`<div class="alert" role="alert">${i("rules.checked.edited")}</div>`:l}
      ${e.stale?a`<div class="alert" role="alert">
            ${i("rules.checked.stale")}
          </div>`:l}
      ${e.loosens?a`<p class="loosens">${i("rules.checked.loosens")}</p>`:l}
      ${s?a`<p>${i("rules.checked.none")}</p>`:l}
      ${t.added.length?a`<p>${i("rules.checked.added")}</p>
            <ul>
              ${t.added.map(n=>this.renderLine(ie(n.rule),n.loosens))}
            </ul>`:l}
      ${t.removed.length?a`<p>${i("rules.checked.removed")}</p>
            <ul>
              ${t.removed.map(n=>this.renderLine(ie(n.rule),n.loosens))}
            </ul>`:l}
      ${t.changed.length?a`<p>${i("rules.checked.changed")}</p>
            <ul>
              ${t.changed.map(n=>this.renderLine(`${ie(n.before)} → ${ie(n.after)}`,n.loosens))}
            </ul>`:l}
      ${this.renderEffects(e)}
    `}renderLine(e,t){return a`<li>${e}${t?a` <span class="loosens">${i("rules.checked.line_loosens")}</span>`:l}</li>`}renderEffects(e){return e.unread?a`<p class="note">${i("rules.effects.unread",{reason:e.unread})}</p>`:e.effects.length===0?a`<p class="note">${i("rules.effects.none")}</p>`:a`<p>${i("rules.effects.some")}</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>${i("common.label.application")}</th>
              <th>${i("rules.effects.column.class")}</th>
              <th>${i("rules.effects.column.from")}</th>
              <th>${i("rules.effects.column.to")}</th>
              <th>${i("rules.effects.column.entities")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.effects.map(t=>this.renderEffect(t))}
          </tbody>
        </table>
      </div>
      <p class="note">${i("rules.effects.note")}</p>`}renderEffect(e){let t=e.count-e.examples.length;return a`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${e.class}</td>
      <td>${e.from}</td>
      <td class=${e.loosens?"loosens":""}>${e.to}</td>
      <td>
        ${t>0?i("rules.effects.more",{count:e.count,examples:e.examples.join(", "),more:t}):`${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`}renderPresets(){return this.presets.length===0?l:a`<h3>${i("rules.presets.heading")}</h3>
      <p class="note">${i("rules.presets.note")}</p>
      ${this.presets.map(e=>a`<p>
            <strong>${e.name}</strong>: ${e.description}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>${i("rules.presets.add")}</button>
          </p>`)}`}};customElements.define("airlock-rules",Ee);var St={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function tr(r){let e={};if(typeof r=="object"&&r!==null){let t=r,s=Array.isArray(t.required)?t.required.filter(n=>typeof n=="string"):[];for(let n of s){let o=t.properties?.[n]?.type;e[n]=typeof o=="string"&&o in St?St[o]:null}}return JSON.stringify(e,null,2)}var Ce=class extends v{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[se,m`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([ee(),ot()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=s.tools??[],this.client=this.clients[0]?.id??"";let n=this.tools[0];n!==void 0&&this.selectTool(n),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=tr(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,s=this.tools?.find(n=>n.name===t);s!==void 0&&this.selectTool(s)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let s;try{s=JSON.parse(this.args)}catch{this.error=i("what_if.not_json");return}this.loading=!0;try{let n=await lt(this.client,this.tool,s);if(t!==this.request)return;this.answer=n,this.error=""}catch(n){t===this.request&&this.fail(n)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?a`<p>${i("what_if.no_client")}</p>`:a`
      <p>${i("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${i("common.label.client")}
            <select @change=${this.onClient}>
              ${this.clients.map(e=>a`<option value=${e.id} ?selected=${e.id===this.client}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >${i("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(e=>a`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >${i("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">${i("what_if.button.foresee")}</button>
      </form>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?a`<p>${i("what_if.asking")}</p>`:l} ${this.answer?this.renderAnswer(this.answer):l}
    `}renderAnswer(e){let t;return e.refusal?t=i("what_if.outcome.refused"):e.filtered?t=i("what_if.outcome.filtered"):e.needs_approval?t=i("what_if.outcome.approval"):t=i("what_if.outcome.runs"),a`<dl>
      ${e.halted?a`<dt>${i("what_if.label.kill_switch")}</dt>
            <dd class="halted">${i("what_if.halted")}</dd>`:l}
      <dt>${i("what_if.label.decision")}</dt>
      <dd>${M(e)}</dd>
      <dt>${i("what_if.label.outcome")}</dt>
      <dd>${t}</dd>
      ${e.refusal?a`<dt>${i("what_if.label.record")}</dt>
            <dd><code>${e.refusal}</code></dd>`:l}
      ${e.object?a`<dt>${i("what_if.label.changes")}</dt>
            <dd><code>${e.object}</code></dd>`:l}
      <dt>${i("common.label.tool")}</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>${i("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${i("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",Ce);var Tt=m`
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
`,Rt=m`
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
`;var Se=class extends v{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1}static styles=[Tt,m`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await et(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await st(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}render(){return a`<main @airlock-rules-changed=${()=>{this.load()}}>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card .header=${i("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${i("app.card.clients")}><airlock-clients></airlock-clients></airlock-card>
      <airlock-card .header=${i("app.card.rules")}><airlock-rules></airlock-rules></airlock-card>
      <airlock-card .header=${i("app.card.in_force")}><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card .header=${i("app.card.what_if")}><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card .header=${i("app.card.changes")}><airlock-changes></airlock-changes></airlock-card>
      <airlock-card .header=${i("app.card.audit")}><airlock-audit></airlock-audit></airlock-card>
    </main>`}renderStatus(e){return a`<airlock-card header="ha-airlock">
      ${e.notices.map(t=>a`<div class="alert" role="alert">${t}</div>`)}
      <dl>
        <dt>${i("app.label.state")}</dt>
        <dd>
          ${e.halted?a`<span class="halted">${i("app.state.halted")}</span>`:a`<span class="running">${i("app.state.running")}</span>`}
          <div>${this.renderSwitch(e.halted)}</div>
          ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:null}
        </dd>
        <dt>${i("app.label.version")}</dt>
        <dd>${e.version}</dd>
        <dt>${i("common.label.rules")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?a`<dt>${i("app.label.rules_broken")}</dt>
              <dd class="halted">${e.rules_broken}</dd>`:null}
        <dt>${i("app.label.page")}</dt>
        <dd><code>${e.bundle_hash}</code></dd>
      </dl>
    </airlock-card>`}renderSwitch(e){return e?a`<button ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?i("app.button.release_confirm"):i("app.button.release")}
      </button>
      ${this.confirm?a`<button @click=${()=>this.confirm=!1}>${i("common.cancel")}</button>`:null}`:a`<button class="stop" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        ${i("app.button.halt")}
      </button>`}};customElements.define("airlock-app",Se);var Pt=Rt.styleSheet;Pt&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Pt]);document.body.append(document.createElement("airlock-app"));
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
