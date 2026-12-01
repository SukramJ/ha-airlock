var I=globalThis,B=I.ShadowRoot&&(I.ShadyCSS===void 0||I.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,ie=Symbol(),ze=new WeakMap,M=class{constructor(e,t,n){if(this._$cssResult$=!0,n!==ie)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(B&&e===void 0){let n=t!==void 0&&t.length===1;n&&(e=ze.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),n&&ze.set(t,e))}return e}toString(){return this.cssText}},Ne=r=>new M(typeof r=="string"?r:r+"",void 0,ie),m=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((n,a,i)=>n+(d=>{if(d._$cssResult$===!0)return d.cssText;if(typeof d=="number")return d;throw Error("Value passed to 'css' function must be a 'css' function result: "+d+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(a)+r[i+1],r[0]);return new M(t,r,ie)},De=(r,e)=>{if(B)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let n=document.createElement("style"),a=I.litNonce;a!==void 0&&n.setAttribute("nonce",a),n.textContent=t.cssText,r.appendChild(n)}},le=B?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let n of e.cssRules)t+=n.cssText;return Ne(t)})(r):r;var{is:Mt,defineProperty:jt,getOwnPropertyDescriptor:Ot,getOwnPropertyNames:qt,getOwnPropertySymbols:Wt,getPrototypeOf:Ut}=Object,J=globalThis,Le=J.trustedTypes,Ft=Le?Le.emptyScript:"",It=J.reactiveElementPolyfillSupport,j=(r,e)=>r,de={toAttribute(r,e){switch(e){case Boolean:r=r?Ft:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},Me=(r,e)=>!Mt(r,e),He={attribute:!0,type:String,converter:de,reflect:!1,useDefault:!1,hasChanged:Me};Symbol.metadata??=Symbol("metadata"),J.litPropertyMetadata??=new WeakMap;var k=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=He){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let n=Symbol(),a=this.getPropertyDescriptor(e,n,t);a!==void 0&&jt(this.prototype,e,a)}}static getPropertyDescriptor(e,t,n){let{get:a,set:i}=Ot(this.prototype,e)??{get(){return this[t]},set(d){this[t]=d}};return{get:a,set(d){let u=a?.call(this);i?.call(this,d),this.requestUpdate(e,u,n)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??He}static _$Ei(){if(this.hasOwnProperty(j("elementProperties")))return;let e=Ut(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(j("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(j("properties"))){let t=this.properties,n=[...qt(t),...Wt(t)];for(let a of n)this.createProperty(a,t[a])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[n,a]of t)this.elementProperties.set(n,a)}this._$Eh=new Map;for(let[t,n]of this.elementProperties){let a=this._$Eu(t,n);a!==void 0&&this._$Eh.set(a,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let n=new Set(e.flat(1/0).reverse());for(let a of n)t.unshift(le(a))}else e!==void 0&&t.push(le(e));return t}static _$Eu(e,t){let n=t.attribute;return n===!1?void 0:typeof n=="string"?n:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let n of t.keys())this.hasOwnProperty(n)&&(e.set(n,this[n]),delete this[n]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return De(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,n){this._$AK(e,n)}_$ET(e,t){let n=this.constructor.elementProperties.get(e),a=this.constructor._$Eu(e,n);if(a!==void 0&&n.reflect===!0){let i=(n.converter?.toAttribute!==void 0?n.converter:de).toAttribute(t,n.type);this._$Em=e,i==null?this.removeAttribute(a):this.setAttribute(a,i),this._$Em=null}}_$AK(e,t){let n=this.constructor,a=n._$Eh.get(e);if(a!==void 0&&this._$Em!==a){let i=n.getPropertyOptions(a),d=typeof i.converter=="function"?{fromAttribute:i.converter}:i.converter?.fromAttribute!==void 0?i.converter:de;this._$Em=a;let u=d.fromAttribute(t,i.type);this[a]=u??this._$Ej?.get(a)??u,this._$Em=null}}requestUpdate(e,t,n,a=!1,i){if(e!==void 0){let d=this.constructor;if(a===!1&&(i=this[e]),n??=d.getPropertyOptions(e),!((n.hasChanged??Me)(i,t)||n.useDefault&&n.reflect&&i===this._$Ej?.get(e)&&!this.hasAttribute(d._$Eu(e,n))))return;this.C(e,t,n)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:n,reflect:a,wrapped:i},d){n&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,d??t??this[e]),i!==!0||d!==void 0)||(this._$AL.has(e)||(this.hasUpdated||n||(t=void 0),this._$AL.set(e,t)),a===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[a,i]of this._$Ep)this[a]=i;this._$Ep=void 0}let n=this.constructor.elementProperties;if(n.size>0)for(let[a,i]of n){let{wrapped:d}=i,u=this[a];d!==!0||this._$AL.has(a)||u===void 0||this.C(a,void 0,i,u)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(n=>n.hostUpdate?.()),this.update(t)):this._$EM()}catch(n){throw e=!1,this._$EM(),n}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};k.elementStyles=[],k.shadowRootOptions={mode:"open"},k[j("elementProperties")]=new Map,k[j("finalized")]=new Map,It?.({ReactiveElement:k}),(J.reactiveElementVersions??=[]).push("2.1.2");var he=globalThis,je=r=>r,V=he.trustedTypes,Oe=V?V.createPolicy("lit-html",{createHTML:r=>r}):void 0,ue="$lit$",A=`lit$${Math.random().toFixed(9).slice(2)}$`,pe="?"+A,Bt=`<${pe}>`,R=document,q=()=>R.createComment(""),W=r=>r===null||typeof r!="object"&&typeof r!="function",ge=Array.isArray,Be=r=>ge(r)||typeof r?.[Symbol.iterator]=="function",ce=`[ 	
\f\r]`,O=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,qe=/-->/g,We=/>/g,T=RegExp(`>|${ce}(?:([^\\s"'>=/]+)(${ce}*=${ce}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Ue=/'/g,Fe=/"/g,Je=/^(?:script|style|textarea|title)$/i,fe=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),o=fe(1),ur=fe(2),pr=fe(3),x=Symbol.for("lit-noChange"),l=Symbol.for("lit-nothing"),Ie=new WeakMap,P=R.createTreeWalker(R,129);function Ve(r,e){if(!ge(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return Oe!==void 0?Oe.createHTML(e):e}var Ze=(r,e)=>{let t=r.length-1,n=[],a,i=e===2?"<svg>":e===3?"<math>":"",d=O;for(let u=0;u<t;u++){let c=r[u],g,v,h=-1,f=0;for(;f<c.length&&(d.lastIndex=f,v=d.exec(c),v!==null);)f=d.lastIndex,d===O?v[1]==="!--"?d=qe:v[1]!==void 0?d=We:v[2]!==void 0?(Je.test(v[2])&&(a=RegExp("</"+v[2],"g")),d=T):v[3]!==void 0&&(d=T):d===T?v[0]===">"?(d=a??O,h=-1):v[1]===void 0?h=-2:(h=d.lastIndex-v[2].length,g=v[1],d=v[3]===void 0?T:v[3]==='"'?Fe:Ue):d===Fe||d===Ue?d=T:d===qe||d===We?d=O:(d=T,a=void 0);let p=d===T&&r[u+1].startsWith("/>")?" ":"";i+=d===O?c+Bt:h>=0?(n.push(g),c.slice(0,h)+ue+c.slice(h)+A+p):c+A+(h===-2?u:p)}return[Ve(r,i+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),n]},U=class r{constructor({strings:e,_$litType$:t},n){let a;this.parts=[];let i=0,d=0,u=e.length-1,c=this.parts,[g,v]=Ze(e,t);if(this.el=r.createElement(g,n),P.currentNode=this.el.content,t===2||t===3){let h=this.el.content.firstChild;h.replaceWith(...h.childNodes)}for(;(a=P.nextNode())!==null&&c.length<u;){if(a.nodeType===1){if(a.hasAttributes())for(let h of a.getAttributeNames())if(h.endsWith(ue)){let f=v[d++],p=a.getAttribute(h).split(A),w=/([.?@])?(.*)/.exec(f);c.push({type:1,index:i,name:w[2],strings:p,ctor:w[1]==="."?K:w[1]==="?"?G:w[1]==="@"?X:N}),a.removeAttribute(h)}else h.startsWith(A)&&(c.push({type:6,index:i}),a.removeAttribute(h));if(Je.test(a.tagName)){let h=a.textContent.split(A),f=h.length-1;if(f>0){a.textContent=V?V.emptyScript:"";for(let p=0;p<f;p++)a.append(h[p],q()),P.nextNode(),c.push({type:2,index:++i});a.append(h[f],q())}}}else if(a.nodeType===8)if(a.data===pe)c.push({type:2,index:i});else{let h=-1;for(;(h=a.data.indexOf(A,h+1))!==-1;)c.push({type:7,index:i}),h+=A.length-1}i++}}static createElement(e,t){let n=R.createElement("template");return n.innerHTML=e,n}};function z(r,e,t=r,n){if(e===x)return e;let a=n!==void 0?t._$Co?.[n]:t._$Cl,i=W(e)?void 0:e._$litDirective$;return a?.constructor!==i&&(a?._$AO?.(!1),i===void 0?a=void 0:(a=new i(r),a._$AT(r,t,n)),n!==void 0?(t._$Co??=[])[n]=a:t._$Cl=a),a!==void 0&&(e=z(r,a._$AS(r,e.values),a,n)),e}var Z=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:n}=this._$AD,a=(e?.creationScope??R).importNode(t,!0);P.currentNode=a;let i=P.nextNode(),d=0,u=0,c=n[0];for(;c!==void 0;){if(d===c.index){let g;c.type===2?g=new D(i,i.nextSibling,this,e):c.type===1?g=new c.ctor(i,c.name,c.strings,this,e):c.type===6&&(g=new Q(i,this,e)),this._$AV.push(g),c=n[++u]}d!==c?.index&&(i=P.nextNode(),d++)}return P.currentNode=R,a}p(e){let t=0;for(let n of this._$AV)n!==void 0&&(n.strings!==void 0?(n._$AI(e,n,t),t+=n.strings.length-2):n._$AI(e[t])),t++}},D=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,n,a){this.type=2,this._$AH=l,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=n,this.options=a,this._$Cv=a?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=z(this,e,t),W(e)?e===l||e==null||e===""?(this._$AH!==l&&this._$AR(),this._$AH=l):e!==this._$AH&&e!==x&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Be(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==l&&W(this._$AH)?this._$AA.nextSibling.data=e:this.T(R.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:n}=e,a=typeof n=="number"?this._$AC(e):(n.el===void 0&&(n.el=U.createElement(Ve(n.h,n.h[0]),this.options)),n);if(this._$AH?._$AD===a)this._$AH.p(t);else{let i=new Z(a,this),d=i.u(this.options);i.p(t),this.T(d),this._$AH=i}}_$AC(e){let t=Ie.get(e.strings);return t===void 0&&Ie.set(e.strings,t=new U(e)),t}k(e){ge(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,n,a=0;for(let i of e)a===t.length?t.push(n=new r(this.O(q()),this.O(q()),this,this.options)):n=t[a],n._$AI(i),a++;a<t.length&&(this._$AR(n&&n._$AB.nextSibling,a),t.length=a)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let n=je(e).nextSibling;je(e).remove(),e=n}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},N=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,n,a,i){this.type=1,this._$AH=l,this._$AN=void 0,this.element=e,this.name=t,this._$AM=a,this.options=i,n.length>2||n[0]!==""||n[1]!==""?(this._$AH=Array(n.length-1).fill(new String),this.strings=n):this._$AH=l}_$AI(e,t=this,n,a){let i=this.strings,d=!1;if(i===void 0)e=z(this,e,t,0),d=!W(e)||e!==this._$AH&&e!==x,d&&(this._$AH=e);else{let u=e,c,g;for(e=i[0],c=0;c<i.length-1;c++)g=z(this,u[n+c],t,c),g===x&&(g=this._$AH[c]),d||=!W(g)||g!==this._$AH[c],g===l?e=l:e!==l&&(e+=(g??"")+i[c+1]),this._$AH[c]=g}d&&!a&&this.j(e)}j(e){e===l?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},K=class extends N{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===l?void 0:e}},G=class extends N{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==l)}},X=class extends N{constructor(e,t,n,a,i){super(e,t,n,a,i),this.type=5}_$AI(e,t=this){if((e=z(this,e,t,0)??l)===x)return;let n=this._$AH,a=e===l&&n!==l||e.capture!==n.capture||e.once!==n.once||e.passive!==n.passive,i=e!==l&&(n===l||a);a&&this.element.removeEventListener(this.name,this,n),i&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Q=class{constructor(e,t,n){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=n}get _$AU(){return this._$AM._$AU}_$AI(e){z(this,e)}},Ke={M:ue,P:A,A:pe,C:1,L:Ze,R:Z,D:Be,V:z,I:D,H:N,N:G,U:X,B:K,F:Q},Jt=he.litHtmlPolyfillSupport;Jt?.(U,D),(he.litHtmlVersions??=[]).push("3.3.3");var Ge=(r,e,t)=>{let n=t?.renderBefore??e,a=n._$litPart$;if(a===void 0){let i=t?.renderBefore??null;n._$litPart$=a=new D(e.insertBefore(q(),i),i,void 0,t??{})}return a._$AI(r),a};var me=globalThis,b=class extends k{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Ge(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return x}};b._$litElement$=!0,b.finalized=!0,me.litElementHydrateSupport?.({LitElement:b});var Vt=me.litElementPolyfillSupport;Vt?.({LitElement:b});(me.litElementVersions??=[]).push("4.2.2");var Xe={"common.cancel":"Abbrechen","common.sending":"Wird gesendet …","common.approve":"Freigeben","common.deny":"Ablehnen","common.by":"von {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Feld","common.label.application":"Anwendung","common.label.client":"Client","common.label.tool":"Tool","common.label.profile":"Profil","common.label.rules":"Regeln","common.label.area":"Bereich","common.label.entity":"Entität","common.label.waiting_since":"Wartet seit","common.error.status":"Der Server antwortete mit {status}.","app.card.approvals":"Wartet auf Freigabe","app.card.clients":"Anwendungen","app.card.rules":"Regeln","app.card.in_force":"Geltende Regeln","app.card.what_if":"Was wäre, wenn","app.card.changes":"Konfigurationsänderungen","app.card.audit":"Audit-Protokoll","app.label.state":"Zustand","app.label.version":"Version","app.label.rules_broken":"Regeln defekt","app.label.page":"Seite","app.label.language":"Sprache","app.language.browser":"Wie der Browser","app.language.en":"English","app.language.de":"Deutsch","app.state.halted":"Angehalten: Jeder Tool-Aufruf wird abgelehnt","app.state.running":"Läuft","app.button.halt":"Alle Tool-Aufrufe anhalten","app.button.release":"Fortsetzen","app.button.release_confirm":"Zum Fortsetzen erneut drücken: Tools laufen wieder","cell.no_rule":"keine Regel","cell.raised":"verschärft","cell.stop":"Stopp: {stop}","audit.broken.title":"Das Audit-Protokoll ist nicht intakt.","audit.broken.detail":"{reason}. Die Einträge unten sind die vor dem Bruch.","audit.intact":"Die Kette ist für alle {count} Einträge intakt, und die Datei endet mit der letzten Zeile, die dieser Server geschrieben hat.","audit.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. Argumente werden wie aufgezeichnet angezeigt, nach der Schwärzung, und hier gekürzt; die Datei enthält sie vollständig.","audit.button.reload":"Neu laden","audit.button.newest":"Neueste","audit.button.older":"Ältere Einträge","audit.column.time":"Zeit","audit.column.event":"Ereignis","audit.column.tool":"Tool","audit.column.decision":"Entscheidung","audit.column.result":"Ergebnis","audit.empty":"Noch nichts aufgezeichnet.","audit.empty_older":"Kein älterer Eintrag.","audit.omitted":"{count} ausgelassen","audit.duration":"{ms} ms","changes.done":"Rückgängig gemacht. Das Objekt ist wieder so wie vor der Änderung.","changes.empty":"Über ha-airlock wurde keine Konfiguration geändert.","changes.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. „Nachher“ ist das, was Home Assistant nach der Änderung enthielt, von ha-airlock zurückgelesen. Rückgängig machen schreibt „Vorher“ zurück, und nur, wenn das Objekt noch so ist, wie „Nachher“ es zeigt; das wird beim Drücken geprüft.","changes.title.created":"{what} erstellt","changes.title.deleted":"{what} gelöscht","changes.title.changed":"{what} geändert","changes.not_made":"— nicht ausgeführt: {reason}","changes.unconfirmed":"— geschrieben, aber nicht bestätigt: {reason}","changes.undone":"— rückgängig gemacht","changes.details":"Vorher und nachher","changes.column.before":"Vorher","changes.column.after":"Nachher","changes.button.undo":"Rückgängig machen","changes.button.undoing":"Wird rückgängig gemacht …","approvals.done.approved":"Freigegeben. Der Aufruf läuft, wenn die Anwendung ihn wiederholt.","approvals.done.denied":"Abgelehnt. Der Aufruf läuft nicht.","approvals.empty":"Kein Aufruf wartet.","approvals.label.state_now":"Zustand jetzt","approvals.label.decided_by":"Entschieden durch","approvals.use.control":"zum Schalten","approvals.use.read":"zum Lesen","approvals.state_unknown":"unbekannt","approvals.verb.creates":"Erstellt","approvals.verb.deletes":"Löscht","approvals.verb.changes":"Ändert","approvals.label.requested_by":"Angefragt von","approvals.label.arguments":"Argumente","approvals.column.now":"Jetzt","approvals.column.after":"Nachher","approvals.note.creation":"Dieses Objekt ist neu: Jeder Wert in der Tabelle wurde von der Anwendung gewählt.","approvals.note.deletion":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.update":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen; die Spalte „Nachher“ ist das, was die Anwendung verlangt. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.summary":"Die fett gedruckte Zeile hat ha-airlock aus den Argumenten geschrieben, nicht die Anwendung. Die Freigabe gilt für genau diesen Aufruf, einmal.","clients.done.approved":"Mit dem Profil {profile} freigegeben. Die Anwendung fährt von selbst fort.","clients.done.denied":"Abgelehnt. Die Anwendung wird darüber informiert.","clients.done.revoked":"Zugriff widerrufen. Die Tokens der Anwendung funktionieren nicht mehr.","clients.waiting.heading":"Wartet auf Freigabe","clients.waiting.empty":"Keine Anwendung wartet.","clients.label.identified_by":"Erkannt an","clients.label.answer_to":"Antwort geht an","clients.loopback":"— eine Adresse auf dem Computer, auf dem die Anwendung läuft. Jedes Programm auf diesem Computer kann sich als diese Anwendung ausgeben.","clients.note.approve_only":"Nur freigeben, wenn dies gerade eben selbst gestartet wurde und der Code oben derselbe ist, den der Browser anzeigt.","clients.profile.choose":"auswählen …","clients.approved.heading":"Freigegeben","clients.approved.empty":"Keine Anwendung ist freigegeben.","clients.label.approved":"Freigegeben","clients.label.last_used":"Zuletzt verwendet","clients.revoke.confirm":"Diesen Zugriff widerrufen? Die Tokens der Anwendung funktionieren sofort nicht mehr.","clients.button.revoke":"Widerrufen","clients.button.revoke_access":"Zugriff widerrufen","rules.summary":"{name} ({id}): {effect} {classes} für {whom}","rules.summary.off":"{summary}, ausgeschaltet","rules.whom.client":"Client {client}","rules.whom.profile":"Profil {profile}","rules.whom.every":"jeden Client","rules.done.applied":"Angewendet: {count} Regeln gelten, im Audit-Protokoll aufgezeichnet.","rules.done.accepted":"Akzeptiert: Die gespeicherten Regeln gelten wieder, und die Annahme ist aufgezeichnet.","rules.done.reset":"Zurückgesetzt: Die einzige Regel ist „{name}“, und das Zurücksetzen ist aufgezeichnet.","rules.preset.not_json":"Der Entwurf ist kein JSON; vor dem Hinzufügen einer Vorlage korrigieren.","rules.preset.no_list":"Der Entwurf enthält keine Liste von Regeln; vor dem Hinzufügen einer Vorlage korrigieren.","rules.preset.added":"„{name}“ ist dem Entwurf hinzugefügt. Den Entwurf prüfen, um zu sehen, was er ändert, und dann anwenden.","rules.broken.title":"Jeder Tool-Aufruf wird abgelehnt.","rules.broken.acceptable":"Unten stehen die gespeicherten Regeln, wie sie gelten würden. Nur akzeptieren, wenn bekannt ist, wer sie geändert hat und warum.","rules.button.accept":"Diese Regeln akzeptieren","rules.button.accept_confirm":"Zum Akzeptieren erneut drücken: Diese Regeln entscheiden jeden Aufruf","rules.broken.unusable":"Die gespeicherte Datei ist nicht verwendbar und kann daher nicht akzeptiert werden. Sie lautet:","rules.button.reset":"Auf „{name}“ zurücksetzen","rules.button.reset_confirm":"Zum Zurücksetzen erneut drücken: Nur „{name}“ bleibt","rules.in_force":"{count} Regeln gelten. Sie entscheiden jeden Tool-Aufruf, mit der strengsten zutreffenden Wirkung; ein Aufruf, auf den keine Regel zutrifft, wird abgelehnt, und eine Liste lässt weg, was keine Regel erlaubt. Eine Konfigurationsänderung wartet immer auf Freigabe.","rules.label.draft":"Entwurf (die Regeln als JSON)","rules.button.check":"Prüfen","rules.button.apply":"Anwenden","rules.button.apply_confirm":"Zum Anwenden erneut drücken: Dies lockert die Regeln","rules.button.discard":"Entwurf verwerfen","rules.button.reread":"Regeln neu lesen","rules.note.apply":"Anwenden wird angeboten, sobald der Entwurf geprüft ist, und nur für den geprüften Text. Hash der geltenden Regeln:","rules.invalid":"Der Entwurf kann nicht angewendet werden: {error}","rules.checked.heading":"Was der Entwurf ändert","rules.checked.edited":"Der Entwurf wurde nach der Prüfung bearbeitet. Erneut prüfen.","rules.checked.stale":"Die geltenden Regeln haben sich geändert, seit diese Seite sie gelesen hat. Den Entwurf verwerfen oder kopieren und von den geltenden Regeln ausgehen.","rules.checked.loosens":"Dieser Entwurf lockert die Regeln: Er lässt Aufrufe laufen, die jetzt abgelehnt werden oder warten.","rules.checked.none":"Keine Regel ändert sich.","rules.checked.added":"Hinzugefügt:","rules.checked.removed":"Entfernt:","rules.checked.changed":"Geändert:","rules.checked.line_loosens":"— lockert","rules.effects.unread":"Was er für jede Entität ändert, konnte nicht gelesen werden: Home Assistant war nicht lesbar: {reason}. Die Regeln oben werden trotzdem verglichen.","rules.effects.none":"Für die freigegebenen Anwendungen wird keine Entität anders entschieden.","rules.effects.some":"Für die freigegebenen Anwendungen werden diese Entitäten anders entschieden:","rules.effects.column.class":"Klasse","rules.effects.column.from":"Von","rules.effects.column.to":"Zu","rules.effects.column.entities":"Entitäten","rules.effects.more":"{count}: {examples} und {more} weitere","rules.effects.note":"Tools, die keine Entität nennen, werden nur anhand der Regeln oben verglichen.","rules.presets.heading":"Vorlagen","rules.presets.note":"Eine Vorlage wird dem Entwurf hinzugefügt; den Entwurf prüfen und anwenden, damit sie gilt.","rules.presets.add":"Zum Entwurf hinzufügen","in_force.no_client":"Noch ist kein MCP-Client freigegeben, daher gelten für keinen Regeln.","in_force.label.domain":"Domain","in_force.placeholder.area":"Bereichs-ID","in_force.placeholder.domain":"Domain","in_force.button.show":"Anzeigen","in_force.loading":"Wird geladen …","in_force.label.list_tools":"Listen-Tools","in_force.no_entity":"Keine Entität trifft zu.","in_force.label.in_registry":"Registriert","in_force.yes":"ja","in_force.no":"nein","in_force.label.devices":"Geräte","in_force.label.floor":"Etage","in_force.label.labels":"Labels","in_force.label.device_class":"Geräteklasse","in_force.label.integration":"Integration","in_force.label.entity_category":"Entitätskategorie","in_force.no_rule":"Keine Regel trifft zu.","what_if.no_client":"Noch ist kein MCP-Client freigegeben, daher lässt sich kein Aufruf durchspielen.","what_if.intro":"Was ha-airlock mit einem Aufruf tun würde, nach den geltenden Regeln und Home Assistant, wie es jetzt ist. Nichts läuft, nichts wird angefragt und nichts wird aufgezeichnet.","what_if.label.arguments":"Argumente (JSON)","what_if.button.foresee":"Durchspielen","what_if.not_json":"Die Argumente sind kein JSON.","what_if.asking":"Wird abgefragt …","what_if.outcome.refused":"Abgelehnt, bevor er läuft.","what_if.outcome.filtered":"Läuft; danach entscheidet der Filter jedes Element, die Regeln oben sagen also nur, dass die Liste läuft.","what_if.outcome.approval":"Wartet auf die Freigabe durch den Besitzer auf dieser Seite.","what_if.outcome.runs":"Läuft.","what_if.label.kill_switch":"Not-Aus","what_if.halted":"Aktiv: Der Aufruf wird allein deshalb abgelehnt. Unten steht, worauf er trifft, sobald fortgesetzt wird.","what_if.label.decision":"Entscheidung","what_if.label.outcome":"Ergebnis","what_if.label.record":"Eintrag","what_if.label.changes":"Ändert","common.error.detail":"{message} Ursache: {detail}","error.request.too_large":"Die Anfrage ist zu groß.","error.request.shape":"Diese Anfrage nimmt der Pfad nicht an.","error.request.not_json":"Die Anfrage muss JSON sein.","error.request.not_administrator":"Nur ein Administrator von Home Assistant kann ha-airlock verwalten.","error.request.page_out_of_date":"Die Seite ist veraltet. Öffne ha-airlock erneut.","error.answer_not_encoded":"Die Antwort konnte nicht kodiert werden.","error.home_assistant_unread":"Home Assistant konnte nicht gelesen werden.","error.audit.record_number":"Das ist keine Eintragsnummer.","error.audit.unread":"Das Audit-Protokoll konnte nicht gelesen werden.","error.changes.unnamed":"Nenne die Änderung.","error.changes.unknown":"Das Journal enthält keine solche Änderung.","error.changes.undone":"Nicht rückgängig gemacht: Die Änderung wurde bereits rückgängig gemacht.","error.changes.not_made":"Nicht rückgängig gemacht: Die Änderung wurde nicht ausgeführt; es gibt nichts rückgängig zu machen.","error.changes.not_undoable":"Nicht rückgängig gemacht: Diese Änderung kann dieser Server nicht rückgängig machen.","error.changes.changed_since":"Nicht rückgängig gemacht: Das Objekt hat sich seitdem geändert.","error.changes.rule_label":"Nicht rückgängig gemacht: Das Objekt ist ein Label, das die Regeln des Besitzers nennen; ha-airlock ändert es nicht.","error.changes.failed":"Das Rückgängigmachen meldete ein Problem.","error.decision_unrecorded":"Die Entscheidung konnte nicht aufgezeichnet werden und ist nicht wirksam geworden.","error.approvals.unnamed":"Nenne den Aufruf und die Entscheidung.","error.approvals.gone":"Dieser Aufruf ist abgelaufen oder wurde bereits entschieden.","error.clients.unnamed":"Nenne die Anfrage und die Entscheidung.","error.clients.profile":"Wähle das Profil, mit dem die Anwendung freigegeben wird.","error.clients.gone":"Diese Anfrage ist abgelaufen oder wurde bereits entschieden.","error.clients.grant_unnamed":"Nenne die Freigabe, die widerrufen werden soll.","error.clients.grant_gone":"Diese Anwendung ist nicht mehr freigegeben.","error.clients.revoke_unsaved":"Der Zugriff ist jetzt beendet, aber die Änderung konnte nicht gespeichert werden. Startet ha-airlock neu, bevor es seine Freigaben das nächste Mal speichert, kann die Anwendung ihren Zugriff zurückerhalten: Prüfe das Protokoll der App und sieh dir diese Liste nach einem Neustart an.","error.in_force.client_unnamed":"Nenne den Client, für den die Regeln gezeigt werden sollen.","error.in_force.client_unknown":"Kein freigegebener Client hat diese ID.","error.in_force.client_profiles":"Der Client hat Freigaben mit verschiedenen Profilen; widerrufe alle bis auf eine.","error.in_force.entity_shape":"Das ist keine Entitäts-ID.","error.in_force.entity_unknown":"Home Assistant kennt diese Entität nicht.","error.rules.not_in_force":"ha-airlock lehnt jeden Aufruf ab: Seine Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.too_long":"Die Regeln sind länger als {limit} Bytes.","error.rules.stale_draft":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Prüfe den Entwurf erneut.","error.rules.stale":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Sieh sie dir erneut an.","error.rules.invalid":"Nichts geändert: Die Regeln sind nicht gültig.","error.rules.not_checked":"Nichts geändert: Der Entwurf wurde nicht gegen die geltenden Regeln geprüft. Prüfe ihn erneut.","error.rules.loosen":"Nichts geändert: Der Entwurf lockert die Regeln. Prüfe ihn und sieh dir zuerst an, was er öffnet.","error.rules.shown_unnamed":"Nenne die Regeln, die gezeigt wurden.","error.rules.in_order":"Nichts geändert: Die gespeicherten Regeln sind in Ordnung.","error.rules.broken":"Nichts geändert: Die gespeicherten Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.failed":"Die Regeln meldeten ein Problem.","error.halt.unnamed":"Sag, ob angehalten oder fortgesetzt werden soll.","error.halt.engaged_unrecorded":"Jetzt angehalten, aber das konnte nicht aufgezeichnet oder gespeichert werden: Ein Neustart kann es aufheben. Prüfe das Protokoll der App.","error.halt.release_unrecorded":"Weiter angehalten: Das Fortsetzen konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App und setze dann erneut fort.","error.halt.press_unrecorded":"Nicht angehalten, aber der Druck konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.preferences.language_unknown":"Wähle Englisch, Deutsch oder die Sprache des Browsers.","error.preferences.unstored":"Die Wahl konnte nicht gespeichert werden. Prüfe das Protokoll der App.","error.what_if.shape":"Die Anfrage ist kein Was-wäre-wenn: Sende Client, Tool und Argumente.","error.what_if.tool_unnamed":"Nenne das Tool.","error.what_if.arguments_not_object":"Die Argumente müssen ein JSON-Objekt sein.","notice.policy_file":"Die Richtliniendatei {path} wird nicht mehr gelesen: Die Regeln auf dieser Seite entscheiden, was eine Anwendung darf. Entferne die Datei, sobald deine Regeln stehen.","stop.unauthenticated":"der Aufrufer ist nicht angemeldet","stop.halted":"der Not-Aus ist aktiv","stop.rate_limited":"der Client hat zu viele Aufrufe gesendet","stop.rules_broken":"die Regeln sind nicht die zuletzt aufgezeichneten","stop.unknown_tool":"dieses Tool gibt es nicht","stop.undeclared_change":"das Tool erklärt nicht, was es ändert","stop.undeclared_action":"das Tool erklärt nicht, was es tut","stop.undeclared_endpoint":"das Tool wollte Home Assistant eine Anfrage senden, die es nicht erklärt","stop.undeclared_subjects":"das Tool erklärt nicht, worum es geht","stop.own_app_unknown":"die eigenen Entitäten der App lassen sich nicht unterscheiden","stop.own_app":"die Entität gehört zur App von ha-airlock selbst","stop.forwards":"die Entität wirkt beim Steuern auf andere Entitäten","stop.invalid_arguments":"die Argumente sind nicht gültig","stop.unresolved":"die Betroffenen konnten nicht gelesen werden","stop.shape_mismatch":"das Ergebnis hat nicht die erklärte Form","stop.filtered":"die Regeln haben Einträge der Liste ausgelassen","stop.too_large":"die Änderung ist zu groß, um sie dem Besitzer vorzulegen","stop.rule_label":"die Änderung betrifft ein Label, das die Regeln des Besitzers nennen, oder ein solches Label lässt sich nicht prüfen","stop.content_unchecked":"ha-airlock kann nicht lesen, was diese Konfiguration tun würde","stop.content_refused":"die Konfiguration enthält etwas, das ha-airlock nicht schreibt","stop.lock_minimum":"die Konfiguration nennt ein Schloss, eine Alarmanlage oder ein Garagen-, Tür- oder Tor-Cover","stop.unknown_entity":"die Konfiguration nennt eine Entität, die Home Assistant nicht kennt","stop.undo":"ein Rückgängigmachen"};var be={"common.cancel":"Cancel","common.sending":"Sending …","common.approve":"Approve","common.deny":"Deny","common.by":"by {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Field","common.label.application":"Application","common.label.client":"Client","common.label.tool":"Tool","common.label.profile":"Profile","common.label.rules":"Rules","common.label.area":"Area","common.label.entity":"Entity","common.label.waiting_since":"Waiting since","common.error.status":"The server answered {status}.","app.card.approvals":"Waiting for your approval","app.card.clients":"Applications","app.card.rules":"Rules","app.card.in_force":"Rules in force","app.card.what_if":"What if","app.card.changes":"Configuration changes","app.card.audit":"Audit log","app.label.state":"State","app.label.version":"Version","app.label.rules_broken":"Rules broken","app.label.page":"Page","app.label.language":"Language","app.language.browser":"As the browser","app.language.en":"English","app.language.de":"Deutsch","app.state.halted":"Halted: every tool call is refused","app.state.running":"Running","app.button.halt":"Halt all tool calls","app.button.release":"Release","app.button.release_confirm":"Press again to release: tools run again","cell.no_rule":"no rule","cell.raised":"raised","cell.stop":"stop: {stop}","audit.broken.title":"The audit log is not intact.","audit.broken.detail":"{reason}. The records below are the ones before the break.","audit.intact":"The chain holds for all {count} records, and the file ends with the last line this server wrote.","audit.note":"Times are shown in this browser's time zone; point at one to see it in UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in full.","audit.button.reload":"Reload","audit.button.newest":"Newest","audit.button.older":"Older records","audit.column.time":"Time","audit.column.event":"Event","audit.column.tool":"Tool","audit.column.decision":"Decision","audit.column.result":"Result","audit.empty":"Nothing is recorded yet.","audit.empty_older":"No older record.","audit.omitted":"{count} omitted","audit.duration":"{ms} ms","changes.done":"Undone. The object is as it was before the change.","changes.empty":"No configuration was changed through ha-airlock.","changes.note":`Times are shown in this browser's time zone; point at one to see it in UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.`,"changes.title.created":"Created {what}","changes.title.deleted":"Deleted {what}","changes.title.changed":"Changed {what}","changes.not_made":"— not made: {reason}","changes.unconfirmed":"— written, but not confirmed: {reason}","changes.undone":"— undone","changes.details":"Before and after","changes.column.before":"Before","changes.column.after":"After","changes.button.undo":"Undo","changes.button.undoing":"Undoing …","approvals.done.approved":"Approved. The call runs when the application repeats it.","approvals.done.denied":"Denied. The call does not run.","approvals.empty":"No call is waiting.","approvals.label.state_now":"State now","approvals.label.decided_by":"Decided by","approvals.use.control":"to switch it","approvals.use.read":"to read it","approvals.state_unknown":"not known","approvals.verb.creates":"Creates","approvals.verb.deletes":"Deletes","approvals.verb.changes":"Changes","approvals.label.requested_by":"Requested by","approvals.label.arguments":"Arguments","approvals.column.now":"Now","approvals.column.after":"After","approvals.note.creation":"This object is new: every value in the table was chosen by the application.","approvals.note.deletion":'The column "Now" was read from Home Assistant by ha-airlock. If the object changes before the call runs, the approval does not apply.',"approvals.note.update":'The column "Now" was read from Home Assistant by ha-airlock; the column "After" is what the application asks for. If the object changes before the call runs, the approval does not apply.',"approvals.note.summary":"The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for exactly this call, once.","clients.done.approved":"Approved with the profile {profile}. The application continues on its own.","clients.done.denied":"Denied. The application is told so.","clients.done.revoked":"Access revoked. The application's tokens no longer work.","clients.waiting.heading":"Waiting for your approval","clients.waiting.empty":"No application is waiting.","clients.label.identified_by":"Identified by","clients.label.answer_to":"Answer goes to","clients.loopback":"— an address on the computer running the application. Any program on that computer can claim to be this application.","clients.note.approve_only":"Approve only if you started this yourself just now and the code above is the one your browser shows.","clients.profile.choose":"choose …","clients.approved.heading":"Approved","clients.approved.empty":"No application is approved.","clients.label.approved":"Approved","clients.label.last_used":"Last used","clients.revoke.confirm":"Revoke this access? The application's tokens stop working at once.","clients.button.revoke":"Revoke","clients.button.revoke_access":"Revoke access","rules.summary":"{name} ({id}): {effect} {classes} for {whom}","rules.summary.off":"{summary}, switched off","rules.whom.client":"client {client}","rules.whom.profile":"profile {profile}","rules.whom.every":"every client","rules.done.applied":"Applied: {count} rules are in force, recorded in the audit log.","rules.done.accepted":"Accepted: the stored rules are in force again, and your acceptance is recorded.","rules.done.reset":'Reset: the only rule is "{name}", and the reset is recorded.',"rules.preset.not_json":"The draft is not JSON; correct it before adding a preset.","rules.preset.no_list":"The draft holds no list of rules; correct it before adding a preset.","rules.preset.added":'"{name}" is added to the draft. Check it to see what it changes, then apply it.',"rules.broken.title":"Every tool call is refused.","rules.broken.acceptable":"Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.","rules.button.accept":"Accept these rules","rules.button.accept_confirm":"Press again to accept: these rules decide every call","rules.broken.unusable":"The stored file cannot be used, so it cannot be accepted. It reads:","rules.button.reset":'Reset to "{name}"',"rules.button.reset_confirm":'Press again to reset: only "{name}" stays',"rules.in_force":"{count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits for approval.","rules.label.draft":"Draft (the rules as JSON)","rules.button.check":"Check","rules.button.apply":"Apply","rules.button.apply_confirm":"Press again to apply: this loosens the rules","rules.button.discard":"Discard the draft","rules.button.reread":"Read the rules again","rules.note.apply":"Apply is offered once the draft is checked, and only for the text that was checked. Hash of the rules in force:","rules.invalid":"The draft cannot be applied: {error}","rules.checked.heading":"What the draft changes","rules.checked.edited":"The draft was edited after the check. Check it again.","rules.checked.stale":"The rules in force changed since this page read them. Discard the draft or copy it, and start from the rules in force.","rules.checked.loosens":"This draft loosens the rules: it lets calls run that are refused or wait now.","rules.checked.none":"No rule changes.","rules.checked.added":"Added:","rules.checked.removed":"Removed:","rules.checked.changed":"Changed:","rules.checked.line_loosens":"— loosens","rules.effects.unread":"What it changes for each entity could not be read: Home Assistant could not be read: {reason}. The rules above are compared all the same.","rules.effects.none":"For the approved applications, no entity is decided otherwise.","rules.effects.some":"For the approved applications, these entities are decided otherwise:","rules.effects.column.class":"Class","rules.effects.column.from":"From","rules.effects.column.to":"To","rules.effects.column.entities":"Entities","rules.effects.more":"{count}: {examples} and {more} more","rules.effects.note":"Tools that name no entity are compared by the rules above only.","rules.presets.heading":"Presets","rules.presets.note":"A preset is added to the draft; check the draft and apply it to put it in force.","rules.presets.add":"Add to the draft","in_force.no_client":"No MCP client is approved yet, so no rules apply to one.","in_force.label.domain":"Domain","in_force.placeholder.area":"area id","in_force.placeholder.domain":"domain","in_force.button.show":"Show","in_force.loading":"Loading …","in_force.label.list_tools":"List tools","in_force.no_entity":"No entity matches.","in_force.label.in_registry":"In registry","in_force.yes":"yes","in_force.no":"no","in_force.label.devices":"Devices","in_force.label.floor":"Floor","in_force.label.labels":"Labels","in_force.label.device_class":"Device class","in_force.label.integration":"Integration","in_force.label.entity_category":"Entity category","in_force.no_rule":"No rule matches.","what_if.no_client":"No MCP client is approved yet, so no call can be foreseen.","what_if.intro":"What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now. Nothing runs, nothing is asked for and nothing is recorded.","what_if.label.arguments":"Arguments (JSON)","what_if.button.foresee":"Foresee","what_if.not_json":"The arguments are not JSON.","what_if.asking":"Asking …","what_if.outcome.refused":"Refused before it runs.","what_if.outcome.filtered":"Runs; the filter then decides each item, so the rules above say only that the list runs.","what_if.outcome.approval":"Waits for the owner's approval in this page.","what_if.outcome.runs":"Runs.","what_if.label.kill_switch":"Kill switch","what_if.halted":"Engaged: the call is refused for that alone. Below is what it meets once released.","what_if.label.decision":"Decision","what_if.label.outcome":"Outcome","what_if.label.record":"Record","what_if.label.changes":"Changes","common.error.detail":"{message} Cause: {detail}","error.request.too_large":"The request is too large.","error.request.shape":"The request is not one this route takes.","error.request.not_json":"The request must be JSON.","error.request.not_administrator":"Only a Home Assistant administrator can manage ha-airlock.","error.request.page_out_of_date":"The page is out of date. Open ha-airlock again.","error.answer_not_encoded":"The answer could not be encoded.","error.home_assistant_unread":"Home Assistant could not be read.","error.audit.record_number":"That is not a record number.","error.audit.unread":"The audit log could not be read.","error.changes.unnamed":"Name the change.","error.changes.unknown":"The journal holds no such change.","error.changes.undone":"Not undone: the change was undone already.","error.changes.not_made":"Not undone: the change was not made; there is nothing to undo.","error.changes.not_undoable":"Not undone: this change cannot be undone by this server.","error.changes.changed_since":"Not undone: the object has changed since.","error.changes.rule_label":"Not undone: the object is a label the owner's rules name, which ha-airlock does not change.","error.changes.failed":"The undo reported a problem.","error.decision_unrecorded":"The decision could not be recorded and did not take effect.","error.approvals.unnamed":"Name the call and the decision.","error.approvals.gone":"That call has expired or was already decided.","error.clients.unnamed":"Name the request and the decision.","error.clients.profile":"Choose the profile the application is approved with.","error.clients.gone":"That request has expired or was already decided.","error.clients.grant_unnamed":"Name the grant to revoke.","error.clients.grant_gone":"That application is not approved any more.","error.clients.revoke_unsaved":"Access ended now, but the change could not be saved. If ha-airlock restarts before it next saves its grants, the application may get its access back: check the App's log, and look at this list after a restart.","error.in_force.client_unnamed":"Name the client to show the rules for.","error.in_force.client_unknown":"No approved client has that id.","error.in_force.client_profiles":"The client holds grants of different profiles; revoke all but one.","error.in_force.entity_shape":"That is not an entity id.","error.in_force.entity_unknown":"Home Assistant does not know that entity.","error.rules.not_in_force":"ha-airlock refuses every call: its rules are not the ones last recorded.","error.rules.too_long":"The rules are longer than {limit} bytes.","error.rules.stale_draft":"Nothing changed: the rules changed since they were shown. Check the draft again.","error.rules.stale":"Nothing changed: the rules changed since they were shown. Look at them again.","error.rules.invalid":"Nothing changed: the rules are not valid.","error.rules.not_checked":"Nothing changed: the draft was not checked against the rules in force. Check it again.","error.rules.loosen":"Nothing changed: the draft loosens the rules. Check it and look at what it opens first.","error.rules.shown_unnamed":"Name the rules that were shown.","error.rules.in_order":"Nothing changed: the stored rules are in order.","error.rules.broken":"Nothing changed: the stored rules are not the ones last recorded.","error.rules.failed":"The rules reported a problem.","error.halt.unnamed":"Say whether to halt or to release.","error.halt.engaged_unrecorded":"Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.","error.halt.release_unrecorded":"Still halted: the release could not be recorded or stored. Check the App's log, then release again.","error.halt.press_unrecorded":"Not halted, but the press could not be recorded or stored. Check the App's log.","error.preferences.language_unknown":"Choose English, German or the browser's language.","error.preferences.unstored":"The choice could not be stored. Check the App's log.","error.what_if.shape":"The request is not a what-if: send client, tool and arguments.","error.what_if.tool_unnamed":"Name the tool.","error.what_if.arguments_not_object":"The arguments must be a JSON object.","notice.policy_file":"The policy file {path} is no longer read: the rules on this page decide what an application may do. Remove the file once your rules are set.","stop.unauthenticated":"the caller is not authenticated","stop.halted":"the kill switch is engaged","stop.rate_limited":"the client sent too many calls","stop.rules_broken":"the rules are not the ones last recorded","stop.unknown_tool":"there is no such tool","stop.undeclared_change":"the tool does not declare what it changes","stop.undeclared_action":"the tool does not declare what it does","stop.undeclared_endpoint":"the tool tried to send Home Assistant a request it does not declare","stop.undeclared_subjects":"the tool does not declare what it is about","stop.own_app_unknown":"the App's own entities cannot be told apart","stop.own_app":"the entity belongs to ha-airlock's own App","stop.forwards":"the entity acts on other entities when it is controlled","stop.invalid_arguments":"the arguments are not valid","stop.unresolved":"the subjects could not be read","stop.shape_mismatch":"the result does not have the declared shape","stop.filtered":"the rules left items of the list out","stop.too_large":"the change is too large to put before the owner","stop.rule_label":"the change touches a label the owner's rules name, or such a label cannot be checked","stop.content_unchecked":"ha-airlock cannot read what this configuration would do","stop.content_refused":"the configuration holds something ha-airlock does not write","stop.lock_minimum":"the configuration names a lock, an alarm panel, or a garage, door or gate cover","stop.unknown_entity":"the configuration names an entity Home Assistant does not know","stop.undo":"an undo"};var Qe=(document.documentElement.lang||"").toLowerCase().split("-")[0]==="de"?"de":"en",Zt=Qe==="de"?Xe:be;function Y(r){return Object.hasOwn(be,r)}function s(r,e){let t=Zt[r];return e===void 0?t:t.replace(/\{(\w+)\}/g,(n,a)=>Object.hasOwn(e,a)?String(e[a]):n)}var Kt=new Intl.DateTimeFormat(Qe,{dateStyle:"medium",timeStyle:"medium"});function E(r){let e=new Date(r);return r===""||Number.isNaN(e.getTime())?r:Kt.format(e)}function C(r){return r===""?"":r.replace("T"," ").replace(/(\.\d+)?Z$/,"")+" UTC"}var Gt=document.querySelector('meta[name="airlock-token"]'),Ye=Gt?.content??"";function et(r){return Y(r.key)?s(r.key,r.params):r.key}function tt(r){let e=`stop.${r}`;return Y(e)?s(e):r}function Xt(r){if(typeof r.key=="string"&&Y(r.key)){let e=typeof r.params=="object"&&r.params!==null?r.params:void 0,t=s(r.key,e);return typeof r.detail=="string"&&r.detail!==""?s("common.error.detail",{message:t,detail:r.detail}):t}return typeof r.error=="string"&&r.error!==""?r.error:void 0}var ve=class extends Error{status;constructor(e,t){super(t),this.status=e}};function $(r){return rt(r,{headers:{"X-Airlock-Token":Ye,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function y(r,e){return rt(r,{method:"POST",headers:{"X-Airlock-Token":Ye,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function rt(r,e){let t=await fetch(r,e);if(!t.ok){let n=s("common.error.status",{status:t.status});try{n=Xt(await t.json())??n}catch{}throw new ve(t.status,n)}return await t.json()}var nt=()=>$("api/v1/status"),ee=["read","control","configure:entity","configure:helper","configure:scene","configure:script","configure:automation"],we=()=>$("api/v1/clients");async function te(){let r=await we(),e=[];for(let t of r.clients??[])e.some(n=>n.id===t.id&&n.profile===t.profile)||e.push(t);return e.sort((t,n)=>t.id===n.id?t.profile.localeCompare(n.profile):t.id<n.id?-1:1),{clients:e}}var st=()=>$("api/v1/clients/waiting");function at(r,e,t){return y("api/v1/clients/decide",{code:r,approve:e,profile:t})}function ot(r){return y("api/v1/halt",{engage:r})}var it=()=>$("api/v1/preferences");function lt(r){return y("api/v1/preferences",{language:r})}function dt(r){return y("api/v1/clients/revoke",{grant:r})}function ct(r,e,t){let n=new URLSearchParams({client:r});return e!==""&&n.set("area",e),t!==""&&n.set("domain",t),$(`api/v1/in-force?${n.toString()}`)}function ht(r,e){let t=new URLSearchParams({entity:r,client:e});return $(`api/v1/explain?${t.toString()}`)}var ut=()=>$("api/v1/tools");function pt(r,e,t){return y("api/v1/what-if",{client:r,tool:e,arguments:t})}function gt(r){return $(r>0?`api/v1/audit?before=${r}`:"api/v1/audit")}var ft=()=>$("api/v1/changes");function mt(r){return y("api/v1/changes/undo",{id:r})}var bt=()=>$("api/v1/approvals");function vt(r,e){return y("api/v1/approvals/decide",{id:r,approve:e})}var wt=()=>$("api/v1/rules");function $t(r,e){return y("api/v1/rules/check",{base:r,rules:e})}function yt(r,e,t){return y("api/v1/rules",{base:r,rules:e,shown:t})}function _t(r){return y("api/v1/rules/accept",{shown:r})}function kt(){return y("api/v1/rules/reset",{})}var At=()=>$("api/v1/presets");var Qt=1e4;function Yt(r){return r<60?s("common.age.seconds",{s:r}):s("common.age.minutes",{m:Math.floor(r/60),s:r%60})}function er(r){return r.change?r.change.creation?s("approvals.verb.creates"):s(r.change.deletion?"approvals.verb.deletes":"approvals.verb.changes"):""}var $e=class extends b{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Qt)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await bt();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await vt(e,t),this.message=t?s("approvals.done.approved"):s("approvals.done.denied"),this.failure=""}catch(n){this.message="",this.failure=n instanceof Error?n.message:String(n)}finally{this.busy="",await this.load()}}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderList(this.waiting):l}
    `}renderList(e){return e.length===0?o`<p>${s("approvals.empty")}</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return o`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(n=>o`<dt>${s("common.label.entity")}</dt>
              <dd>${n.id}${n.name?` — ${n.name}`:""}</dd>
              <dt>${s("approvals.label.state_now")}</dt>
              <dd>${n.known?n.state:s("approvals.state_unknown")}</dd>
              ${n.rules?.length?o`<dt>${s("approvals.label.decided_by")}</dt>
                    <dd>
                      ${n.use==="control"?`${s("approvals.use.control")}: `:""}${n.use==="read"?`${s("approvals.use.read")}: `:""}${n.rules.join(", ")}
                    </dd>`:l}`)}
        ${t?o`<dt>${er(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:l}
        <dt>${s("approvals.label.requested_by")}</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>${s("common.label.tool")}</dt>
        <dd>${e.tool}</dd>
        <dt>${s("approvals.label.arguments")}</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>${s("common.label.waiting_since")}</dt>
        <dd>${Yt(e.waiting_seconds)}</dd>
      </dl>
      ${t?o`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${s("common.column.field")}</th>
                    <th>${t.creation?"—":s("approvals.column.now")}</th>
                    <th>${t.deletion?"—":s("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(n=>this.renderRow(n))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${s(t.creation?"approvals.note.creation":t.deletion?"approvals.note.deletion":"approvals.note.update")}
              ${t.note??""}
            </p>`:l}
      <p class="note">${s("approvals.note.summary")}</p>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!0)}}>
        ${this.busy===e.id?s("common.sending"):s("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!1)}}>${s("common.deny")}</button>
    </section>`}renderRow(e){return o`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?o`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?o`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-approvals",$e);var xt=400;function tr(r){if(r==null)return"";let e=JSON.stringify(r),t=Array.from(e);return t.length>xt?`${t.slice(0,xt).join("")} …`:e}var ye=class extends b{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let n=await gt(e);if(t!==this.request)return;this.page=n,this.from=e,this.error=""}catch(n){t===this.request&&(this.error=n instanceof Error?n.message:String(n))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${e?this.renderPage(e):l}
    `}renderPage(e){return o`
      ${e.broken?o`<div class="alert" role="alert">
            <strong>${s("audit.broken.title")}</strong> ${s("audit.broken.detail",{reason:e.broken})}
          </div>`:o`<p class="ok">
            ${s("audit.intact",{count:e.verified})}
          </p>`}
      <p class="note">${s("audit.note")}</p>
      <div class="nav">
        <button ?disabled=${this.loading} @click=${()=>{this.load(0)}}>
          ${this.from===0?s("audit.button.reload"):s("audit.button.newest")}
        </button>
        <button ?disabled=${this.loading||e.older===0} @click=${()=>{this.load(e.older)}}>
          ${s("audit.button.older")}
        </button>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>${s("audit.column.time")}</th>
              <th>${s("audit.column.event")}</th>
              <th>${s("common.label.application")}</th>
              <th>${s("audit.column.tool")}</th>
              <th>${s("audit.column.decision")}</th>
              <th>${s("audit.column.result")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.records.length===0?o`<tr>
                  <td colspan="7">${this.from===0?s("audit.empty"):s("audit.empty_older")}</td>
                </tr>`:e.records.map(t=>this.renderRecord(t))}
          </tbody>
        </table>
      </div>
    `}renderRecord(e){let t=tr(e.arguments),n=e.rules??[];return o`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap" title=${C(e.time)}>${E(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?o`<br /><small>${s("common.by",{name:e.approver})}</small>`:l}</td>
      <td>${e.tool??""}${t?o`<br /><code>${t}</code>`:l}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${s("audit.omitted",{count:e.omitted})}`:""}
        ${n.length>0?o`<br /><small>${n.join(", ")}</small>`:l}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?o`<br /><small>${s("audit.duration",{ms:e.duration_ms})}</small>`:l}
      </td>
    </tr>`}};customElements.define("airlock-audit",ye);var _e=class extends b{static properties={header:{}};constructor(){super(),this.header=""}static styles=m`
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
  `;render(){return o`${this.header?o`<h2>${this.header}</h2>`:null}
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",_e);function rr(r){let e=r.change,t=`${e.kind}${e.object?` ${e.object}`:""}`;return e.creation?s("changes.title.created",{what:t}):s(e.deletion?"changes.title.deleted":"changes.title.changed",{what:t})}var ke=class extends b{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await ft();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await mt(e),this.message=s("changes.done"),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.made?this.renderList(this.made):l}
    `}renderList(e){return e.length===0?o`<p>${s("changes.empty")}</p>`:o`
      <p class="note">${s("changes.note")}</p>
      ${e.map(t=>this.renderChange(t))}
    `}renderChange(e){let t=e.change;return o`<section>
      <p>
        <strong>${rr(e)}</strong>
        ${e.failed?o`<span class="warn">${s("changes.not_made",{reason:e.failed})}</span>`:e.undone?o`${s("changes.undone")} <span title=${C(e.undone.time)}>${E(e.undone.time)}</span>
                <small>${s("common.by",{name:e.undone.by})}</small>`:l}
        ${e.unconfirmed?o`<span class="warn">${s("changes.unconfirmed",{reason:e.unconfirmed})}</span>`:l}
        <br /><small
          ><span title=${C(e.time)}>${E(e.time)}</span> ·
          ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
        >
      </p>
      <details>
        <summary>${s("changes.details")}</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>${s("common.column.field")}</th>
                <th>${s("changes.column.before")}</th>
                <th>${s("changes.column.after")}</th>
              </tr>
            </thead>
            <tbody>
              ${t.rows.map(n=>this.renderRow(n))}
            </tbody>
          </table>
        </div>
      </details>
      ${e.undoable?o`<button ?disabled=${this.busy!==""} @click=${()=>{this.undo(e.id)}}>
            ${this.busy===e.id?s("changes.button.undoing"):s("changes.button.undo")}
          </button>`:l}
    </section>`}renderRow(e){return o`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?o`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?o`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-changes",ke);var Et={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},Ct=r=>(...e)=>({_$litDirective$:r,values:e}),re=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,n){this._$Ct=e,this._$AM=t,this._$Ci=n}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:nr}=Ke,St=r=>r;var Tt=()=>document.createComment(""),L=(r,e,t)=>{let n=r._$AA.parentNode,a=e===void 0?r._$AB:e._$AA;if(t===void 0){let i=n.insertBefore(Tt(),a),d=n.insertBefore(Tt(),a);t=new nr(i,d,r,r.options)}else{let i=t._$AB.nextSibling,d=t._$AM,u=d!==r;if(u){let c;t._$AQ?.(r),t._$AM=r,t._$AP!==void 0&&(c=r._$AU)!==d._$AU&&t._$AP(c)}if(i!==a||u){let c=t._$AA;for(;c!==i;){let g=St(c).nextSibling;St(n).insertBefore(c,a),c=g}}}return t},S=(r,e,t=r)=>(r._$AI(e,t),r),sr={},Pt=(r,e=sr)=>r._$AH=e,Rt=r=>r._$AH,ne=r=>{r._$AR(),r._$AA.remove()};var zt=(r,e,t)=>{let n=new Map;for(let a=e;a<=t;a++)n.set(r[a],a);return n},Ae=Ct(class extends re{constructor(r){if(super(r),r.type!==Et.CHILD)throw Error("repeat() can only be used in text expressions")}dt(r,e,t){let n;t===void 0?t=e:e!==void 0&&(n=e);let a=[],i=[],d=0;for(let u of r)a[d]=n?n(u,d):d,i[d]=t(u,d),d++;return{values:i,keys:a}}render(r,e,t){return this.dt(r,e,t).values}update(r,[e,t,n]){let a=Rt(r),{values:i,keys:d}=this.dt(e,t,n);if(!Array.isArray(a))return this.ut=d,i;let u=this.ut??=[],c=[],g,v,h=0,f=a.length-1,p=0,w=i.length-1;for(;h<=f&&p<=w;)if(a[h]===null)h++;else if(a[f]===null)f--;else if(u[h]===d[p])c[p]=S(a[h],i[p]),h++,p++;else if(u[f]===d[w])c[w]=S(a[f],i[w]),f--,w--;else if(u[h]===d[w])c[w]=S(a[h],i[w]),L(r,c[w+1],a[h]),h++,w--;else if(u[f]===d[p])c[p]=S(a[f],i[p]),L(r,a[h],a[f]),f--,p++;else if(g===void 0&&(g=zt(d,p,w),v=zt(u,h,f)),g.has(u[h]))if(g.has(u[f])){let _=v.get(d[p]),oe=_!==void 0?a[_]:null;if(oe===null){let Re=L(r,a[h]);S(Re,i[p]),c[p]=Re}else c[p]=S(oe,i[p]),L(r,a[h],oe),a[_]=null;p++}else ne(a[f]),f--;else ne(a[h]),h++;for(;p<=w;){let _=L(r,c[w+1]);S(_,i[p]),c[p++]=_}for(;h<=f;){let _=a[h++];_!==null&&ne(_)}return this.ut=d,Pt(r,c),x}});var ar=1e4;function or(r){return r<60?s("common.age.seconds",{s:r}):s("common.age.minutes",{m:Math.floor(r/60),s:r%60})}var xe=class extends b{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},ar)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,n]=await Promise.all([st(),we()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=n.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(n){this.message="",this.failure=n instanceof Error?n.message:String(n)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let n=t?this.chosen[e]??"":"";this.press(e,async()=>(await at(e,t,n),t?s("clients.done.approved",{profile:n}):s("clients.done.denied")))}revoke(e){this.press(e,async()=>(await dt(e),s("clients.done.revoked")))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderWaiting(this.waiting):l}
      ${this.approved?this.renderApproved(this.approved):l}
    `}renderWaiting(e){return o`<h3>${s("clients.waiting.heading")}</h3>
      ${e.length===0?o`<p>${s("clients.waiting.empty")}</p>`:Ae(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return o`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>${s("common.label.application")}</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>${s("clients.label.identified_by")}</dt>
        <dd>${e.client_host}</dd>
        <dt>${s("clients.label.answer_to")}</dt>
        <dd>
          ${e.redirect_host}${e.loopback?o` <span class="warn">${s("clients.loopback")}</span>`:l}
        </dd>
        <dt>${s("common.label.waiting_since")}</dt>
        <dd>${or(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">${s("clients.note.approve_only")}</p>
      <label
        >${s("common.label.profile")}
        <select @change=${n=>this.onProfile(e.code,n)}>
          <option value="" ?selected=${t===""}>${s("clients.profile.choose")}</option>
          ${this.profiles.map(n=>o`<option value=${n} ?selected=${n===t}>${n}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?s("common.sending"):s("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>${s("common.deny")}</button>
    </section>`}renderApproved(e){return o`<h3>${s("clients.approved.heading")}</h3>
      ${e.length===0?o`<p>${s("clients.approved.empty")}</p>`:Ae(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return o`<section>
      <dl>
        <dt>${s("common.label.application")}</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>${s("common.label.profile")}</dt>
        <dd>${e.profile}</dd>
        <dt>${s("clients.label.approved")}</dt>
        <dd title=${C(e.created)}>${E(e.created)}</dd>
        <dt>${s("clients.label.last_used")}</dt>
        <dd title=${C(e.last_used)}>${E(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?o`<p>${s("clients.revoke.confirm")}</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?s("common.sending"):s("clients.button.revoke")}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>${s("common.cancel")}</button>`:o`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>${s("clients.button.revoke_access")}</button>`}
    </section>`}};customElements.define("airlock-clients",xe);var se=m`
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
`;function H(r){let e=r.effect==="allow"||r.effect==="ask"||r.effect==="deny",t=r.rules??[];return o`${r.effect?o`<span class="chip ${e?r.effect:""}">${r.effect}</span>`:l}${r.no_match?o`<span class="marker">${s("cell.no_rule")}</span>`:l}${r.raised?o`<span class="marker">${s("cell.raised")}</span>`:l}
    ${r.stop?o`<span class="rules">${s("cell.stop",{stop:tt(r.stop)})}</span>`:t.length>0?o`<span class="rules">${t.join(", ")}</span>`:l}`}var Ee=class extends b{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[se,m`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await te();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let n=this.clients[0];n!==void 0&&(this.client=n.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await ct(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,n=this.client;this.explain=void 0;try{let a=await ht(e,n);if(t!==this.request)return;this.explain=a,this.error=""}catch(a){t===this.request&&this.fail(a)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?o`<p>${s("in_force.no_client")}</p>`:o`
      <form @submit=${this.onSubmit}>
        <label
          >${s("common.label.client")}
          <select @change=${this.onClient}>
            ${this.clients.map(e=>o`<option value=${e.id} ?selected=${e.id===this.client}>
                  ${e.name||e.id} (${e.profile})
                </option>`)}
          </select>
        </label>
        <label
          >${s("common.label.area")}
          <input name="area" .value=${this.area} placeholder=${s("in_force.placeholder.area")} autocomplete="off" />
        </label>
        <label
          >${s("in_force.label.domain")}
          <input name="domain" .value=${this.domain} placeholder=${s("in_force.placeholder.domain")} autocomplete="off" />
        </label>
        <button class="apply" type="submit">${s("in_force.button.show")}</button>
      </form>
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?o`<p>${s("in_force.loading")}</p>`:l}
      ${this.inForce?this.renderInForce(this.inForce):l}
      ${this.explain?this.renderExplain(this.explain):l}
    `}renderInForce(e){let t=e.rows??[],n=this.explain?.row.entity_id;return o`
      <dl class="meta">
        <dt>${s("common.label.rules")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>${s("common.label.profile")}</dt>
        <dd>${e.client.profile}</dd>
        <dt>${s("in_force.label.list_tools")}</dt>
        <dd>${H(e.list_runs)}</dd>
      </dl>
      ${t.length===0?o`<p>${s("in_force.no_entity")}</p>`:o`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${s("common.label.entity")}</th>
                  <th>${s("common.label.area")}</th>
                  ${ee.map(a=>o`<th>${a}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(a=>this.renderRow(a,a.entity_id===n))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return o`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||o`<span class="absent">—</span>`}</td>
      ${ee.map(a=>{let i=e.classes[a];return o`<td>
          ${i?H(i):o`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,n=a=>(a??[]).length>0?(a??[]).join(", "):"—";return o`<section class="explain">
      <h3>${t.entity_id}</h3>
      <dl class="meta">
        <dt>${s("in_force.label.in_registry")}</dt>
        <dd>${t.in_registry?s("in_force.yes"):s("in_force.no")}</dd>
        <dt>${s("in_force.label.devices")}</dt>
        <dd>${n(t.devices)}</dd>
        <dt>${s("common.label.area")}</dt>
        <dd>${t.area||"—"}</dd>
        <dt>${s("in_force.label.floor")}</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>${s("in_force.label.labels")}</dt>
        <dd>${n(t.labels)}</dd>
        <dt>${s("in_force.label.device_class")}</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>${s("in_force.label.integration")}</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>${s("in_force.label.entity_category")}</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${ee.map(a=>{let i=e.row.classes[a];if(i===void 0)return l;let d=e.matches[a]??[];return o`<h4>${a}: ${H(i)}</h4>
          ${d.length===0?o`<p class="absent">${s("in_force.no_rule")}</p>`:o`<ul>
                ${d.map(u=>o`<li><code>${u.rule}</code>: ${u.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",Ee);var Ce="Read everything";function F(r){return r instanceof Error?r.message:String(r)}function ae(r){let e=r.clients.client?s("rules.whom.client",{client:r.clients.client}):r.clients.profile?s("rules.whom.profile",{profile:r.clients.profile}):s("rules.whom.every"),t=s("rules.summary",{name:r.name,id:r.id,effect:r.effect,classes:r.classes.join(", "),whom:e});return r.enabled?t:s("rules.summary.off",{summary:t})}var Se=class extends b{static properties={set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets()}async load(e){try{let t=await wt();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=F(t)}}async loadPresets(){try{this.presets=(await At()).presets}catch(e){this.error=F(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await $t(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=F(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply";return}this.busy=!0,this.confirm="";try{let t=await yt(this.set.hash,this.checkedText,e.shown);this.message=s("rules.done.applied",{count:t.count}),this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=F(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||!this.set)){if(this.confirm!==e){this.confirm=e;return}this.busy=!0,this.confirm="";try{e==="accept"?(await _t(this.set.hash),this.message=s("rules.done.accepted")):(await kt(),this.message=s("rules.done.reset",{name:Ce})),this.failure="",this.changed()}catch(t){this.failure=F(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure=s("rules.preset.not_json");return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure=s("rules.preset.no_list");return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=s("rules.preset.added",{name:e.name})}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):l}
    `}renderBroken(e){return o`
      <div class="alert" role="alert"><strong>${s("rules.broken.title")}</strong> ${e.broken}</div>
      ${e.acceptable?o`<p>${s("rules.broken.acceptable")}</p>
            <pre>${e.text}</pre>
            <button ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?s("rules.button.accept_confirm"):s("rules.button.accept")}
            </button>`:e.text?o`<p>${s("rules.broken.unusable")}</p>
              <pre>${e.text}</pre>`:l}
      <button class="stop" ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?s("rules.button.reset_confirm",{name:Ce}):s("rules.button.reset",{name:Ce})}
      </button>
      ${this.confirm?o`<button @click=${()=>this.confirm=""}>${s("common.cancel")}</button>`:l}
    `}renderEditor(e){let t=this.draft!==e.text;return o`
      <p>${s("rules.in_force",{count:e.count})}</p>
      <label for="draft" class="note">${s("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>
      <div>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>${s("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens?"stop":""}
          ?disabled=${this.busy||!this.applicable()}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?s("rules.button.apply_confirm"):s("rules.button.apply")}
        </button>
        ${this.confirm?o`<button @click=${()=>this.confirm=""}>${s("common.cancel")}</button>`:l}
        <button ?disabled=${this.busy} @click=${()=>{this.load(!0)}}>
          ${t?s("rules.button.discard"):s("rules.button.reread")}
        </button>
      </div>
      <p class="note">
        ${s("rules.note.apply")}
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):l} ${this.renderPresets()}
    `}renderChecked(e){if(!e.valid)return o`<div class="alert" role="alert">${s("rules.invalid",{error:e.error??""})}</div>`;let t=e.rules,n=t.added.length+t.removed.length+t.changed.length===0;return o`
      <h3>${s("rules.checked.heading")}</h3>
      ${this.checkedText!==this.draft?o`<div class="alert" role="alert">${s("rules.checked.edited")}</div>`:l}
      ${e.stale?o`<div class="alert" role="alert">
            ${s("rules.checked.stale")}
          </div>`:l}
      ${e.loosens?o`<p class="loosens">${s("rules.checked.loosens")}</p>`:l}
      ${n?o`<p>${s("rules.checked.none")}</p>`:l}
      ${t.added.length?o`<p>${s("rules.checked.added")}</p>
            <ul>
              ${t.added.map(a=>this.renderLine(ae(a.rule),a.loosens))}
            </ul>`:l}
      ${t.removed.length?o`<p>${s("rules.checked.removed")}</p>
            <ul>
              ${t.removed.map(a=>this.renderLine(ae(a.rule),a.loosens))}
            </ul>`:l}
      ${t.changed.length?o`<p>${s("rules.checked.changed")}</p>
            <ul>
              ${t.changed.map(a=>this.renderLine(`${ae(a.before)} → ${ae(a.after)}`,a.loosens))}
            </ul>`:l}
      ${this.renderEffects(e)}
    `}renderLine(e,t){return o`<li>${e}${t?o` <span class="loosens">${s("rules.checked.line_loosens")}</span>`:l}</li>`}renderEffects(e){return e.unread?o`<p class="note">${s("rules.effects.unread",{reason:e.unread})}</p>`:e.effects.length===0?o`<p class="note">${s("rules.effects.none")}</p>`:o`<p>${s("rules.effects.some")}</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>${s("common.label.application")}</th>
              <th>${s("rules.effects.column.class")}</th>
              <th>${s("rules.effects.column.from")}</th>
              <th>${s("rules.effects.column.to")}</th>
              <th>${s("rules.effects.column.entities")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.effects.map(t=>this.renderEffect(t))}
          </tbody>
        </table>
      </div>
      <p class="note">${s("rules.effects.note")}</p>`}renderEffect(e){let t=e.count-e.examples.length;return o`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${e.class}</td>
      <td>${e.from}</td>
      <td class=${e.loosens?"loosens":""}>${e.to}</td>
      <td>
        ${t>0?s("rules.effects.more",{count:e.count,examples:e.examples.join(", "),more:t}):`${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`}renderPresets(){return this.presets.length===0?l:o`<h3>${s("rules.presets.heading")}</h3>
      <p class="note">${s("rules.presets.note")}</p>
      ${this.presets.map(e=>o`<p>
            <strong>${e.name}</strong>: ${e.description}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>${s("rules.presets.add")}</button>
          </p>`)}`}};customElements.define("airlock-rules",Se);var Nt={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function ir(r){let e={};if(typeof r=="object"&&r!==null){let t=r,n=Array.isArray(t.required)?t.required.filter(a=>typeof a=="string"):[];for(let a of n){let i=t.properties?.[a]?.type;e[a]=typeof i=="string"&&i in Nt?Nt[i]:null}}return JSON.stringify(e,null,2)}var Te=class extends b{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[se,m`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,n]=await Promise.all([te(),ut()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=n.tools??[],this.client=this.clients[0]?.id??"";let a=this.tools[0];a!==void 0&&this.selectTool(a),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=ir(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,n=this.tools?.find(a=>a.name===t);n!==void 0&&this.selectTool(n)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let n;try{n=JSON.parse(this.args)}catch{this.error=s("what_if.not_json");return}this.loading=!0;try{let a=await pt(this.client,this.tool,n);if(t!==this.request)return;this.answer=a,this.error=""}catch(a){t===this.request&&this.fail(a)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?o`<p>${s("what_if.no_client")}</p>`:o`
      <p>${s("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${s("common.label.client")}
            <select @change=${this.onClient}>
              ${this.clients.map(e=>o`<option value=${e.id} ?selected=${e.id===this.client}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >${s("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(e=>o`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >${s("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">${s("what_if.button.foresee")}</button>
      </form>
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?o`<p>${s("what_if.asking")}</p>`:l} ${this.answer?this.renderAnswer(this.answer):l}
    `}renderAnswer(e){let t;return e.refusal?t=s("what_if.outcome.refused"):e.filtered?t=s("what_if.outcome.filtered"):e.needs_approval?t=s("what_if.outcome.approval"):t=s("what_if.outcome.runs"),o`<dl>
      ${e.halted?o`<dt>${s("what_if.label.kill_switch")}</dt>
            <dd class="halted">${s("what_if.halted")}</dd>`:l}
      <dt>${s("what_if.label.decision")}</dt>
      <dd>${H(e)}</dd>
      <dt>${s("what_if.label.outcome")}</dt>
      <dd>${t}</dd>
      ${e.refusal?o`<dt>${s("what_if.label.record")}</dt>
            <dd><code>${e.refusal}</code></dd>`:l}
      ${e.object?o`<dt>${s("what_if.label.changes")}</dt>
            <dd><code>${e.object}</code></dd>`:l}
      <dt>${s("common.label.tool")}</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>${s("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${s("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",Te);var Dt=m`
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
`,Lt=m`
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
`;var Pe=class extends b{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0},language:{state:!0},languageFailure:{state:!0}};constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1,this.language=void 0,this.languageFailure=""}static styles=[Dt,m`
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
    `];connectedCallback(){super.connectedCallback(),this.load(),this.loadLanguage()}async loadLanguage(){try{this.language=(await it()).language,this.languageFailure=""}catch(e){this.languageFailure=e instanceof Error?e.message:String(e)}}async setLanguage(e){try{await lt(e.value),location.reload()}catch(t){e.value=this.language??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async load(){try{this.status=await nt(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await ot(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}render(){return o`<main @airlock-rules-changed=${()=>{this.load()}}>
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card .header=${s("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${s("app.card.clients")}><airlock-clients></airlock-clients></airlock-card>
      <airlock-card .header=${s("app.card.rules")}><airlock-rules></airlock-rules></airlock-card>
      <airlock-card .header=${s("app.card.in_force")}><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card .header=${s("app.card.what_if")}><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card .header=${s("app.card.changes")}><airlock-changes></airlock-changes></airlock-card>
      <airlock-card .header=${s("app.card.audit")}><airlock-audit></airlock-audit></airlock-card>
    </main>`}renderStatus(e){return o`<airlock-card header="ha-airlock">
      ${e.notices.map(t=>o`<div class="alert" role="alert">${et(t)}</div>`)}
      <dl>
        <dt>${s("app.label.state")}</dt>
        <dd>
          ${e.halted?o`<span class="halted">${s("app.state.halted")}</span>`:o`<span class="running">${s("app.state.running")}</span>`}
          <div>${this.renderSwitch(e.halted)}</div>
          ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:null}
        </dd>
        <dt>${s("app.label.version")}</dt>
        <dd>${e.version}</dd>
        <dt>${s("common.label.rules")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?o`<dt>${s("app.label.rules_broken")}</dt>
              <dd class="halted">${e.rules_broken}</dd>`:null}
        <dt>${s("app.label.page")}</dt>
        <dd><code>${e.bundle_hash}</code></dd>
        <dt>${s("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
      </dl>
    </airlock-card>`}renderLanguage(){let e=[["",s("app.language.browser")],["en",s("app.language.en")],["de",s("app.language.de")]];return o`<select
        aria-label=${s("app.label.language")}
        ?disabled=${this.language===void 0}
        @change=${t=>{this.setLanguage(t.target)}}
      >
        ${e.map(([t,n])=>o`<option value=${t} ?selected=${this.language===t}>${n}</option>`)}
      </select>
      ${this.languageFailure?o`<div class="alert" role="alert">${this.languageFailure}</div>`:null}`}renderSwitch(e){return e?o`<button ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?s("app.button.release_confirm"):s("app.button.release")}
      </button>
      ${this.confirm?o`<button @click=${()=>this.confirm=!1}>${s("common.cancel")}</button>`:null}`:o`<button class="stop" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        ${s("app.button.halt")}
      </button>`}};customElements.define("airlock-app",Pe);var Ht=Lt.styleSheet;Ht&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Ht]);document.body.append(document.createElement("airlock-app"));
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
