var F=globalThis,B=F.ShadowRoot&&(F.ShadyCSS===void 0||F.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,de=Symbol(),Le=new WeakMap,H=class{constructor(e,t,a){if(this._$cssResult$=!0,a!==de)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(B&&e===void 0){let a=t!==void 0&&t.length===1;a&&(e=Le.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),a&&Le.set(t,e))}return e}toString(){return this.cssText}},je=r=>new H(typeof r=="string"?r:r+"",void 0,de),g=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((a,i,l)=>a+(d=>{if(d._$cssResult$===!0)return d.cssText;if(typeof d=="number")return d;throw Error("Value passed to 'css' function must be a 'css' function result: "+d+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+r[l+1],r[0]);return new H(t,r,de)},He=(r,e)=>{if(B)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let a=document.createElement("style"),i=F.litNonce;i!==void 0&&a.setAttribute("nonce",i),a.textContent=t.cssText,r.appendChild(a)}},ce=B?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let a of e.cssRules)t+=a.cssText;return je(t)})(r):r;var{is:Wt,defineProperty:qt,getOwnPropertyDescriptor:Ot,getOwnPropertyNames:It,getOwnPropertySymbols:Ut,getPrototypeOf:Ft}=Object,J=globalThis,Me=J.trustedTypes,Bt=Me?Me.emptyScript:"",Jt=J.reactiveElementPolyfillSupport,M=(r,e)=>r,he={toAttribute(r,e){switch(e){case Boolean:r=r?Bt:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},qe=(r,e)=>!Wt(r,e),We={attribute:!0,type:String,converter:he,reflect:!1,useDefault:!1,hasChanged:qe};Symbol.metadata??=Symbol("metadata"),J.litPropertyMetadata??=new WeakMap;var x=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=We){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let a=Symbol(),i=this.getPropertyDescriptor(e,a,t);i!==void 0&&qt(this.prototype,e,i)}}static getPropertyDescriptor(e,t,a){let{get:i,set:l}=Ot(this.prototype,e)??{get(){return this[t]},set(d){this[t]=d}};return{get:i,set(d){let u=i?.call(this);l?.call(this,d),this.requestUpdate(e,u,a)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??We}static _$Ei(){if(this.hasOwnProperty(M("elementProperties")))return;let e=Ft(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(M("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(M("properties"))){let t=this.properties,a=[...It(t),...Ut(t)];for(let i of a)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[a,i]of t)this.elementProperties.set(a,i)}this._$Eh=new Map;for(let[t,a]of this.elementProperties){let i=this._$Eu(t,a);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let a=new Set(e.flat(1/0).reverse());for(let i of a)t.unshift(ce(i))}else e!==void 0&&t.push(ce(e));return t}static _$Eu(e,t){let a=t.attribute;return a===!1?void 0:typeof a=="string"?a:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let a of t.keys())this.hasOwnProperty(a)&&(e.set(a,this[a]),delete this[a]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return He(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,a){this._$AK(e,a)}_$ET(e,t){let a=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,a);if(i!==void 0&&a.reflect===!0){let l=(a.converter?.toAttribute!==void 0?a.converter:he).toAttribute(t,a.type);this._$Em=e,l==null?this.removeAttribute(i):this.setAttribute(i,l),this._$Em=null}}_$AK(e,t){let a=this.constructor,i=a._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let l=a.getPropertyOptions(i),d=typeof l.converter=="function"?{fromAttribute:l.converter}:l.converter?.fromAttribute!==void 0?l.converter:he;this._$Em=i;let u=d.fromAttribute(t,l.type);this[i]=u??this._$Ej?.get(i)??u,this._$Em=null}}requestUpdate(e,t,a,i=!1,l){if(e!==void 0){let d=this.constructor;if(i===!1&&(l=this[e]),a??=d.getPropertyOptions(e),!((a.hasChanged??qe)(l,t)||a.useDefault&&a.reflect&&l===this._$Ej?.get(e)&&!this.hasAttribute(d._$Eu(e,a))))return;this.C(e,t,a)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:a,reflect:i,wrapped:l},d){a&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,d??t??this[e]),l!==!0||d!==void 0)||(this._$AL.has(e)||(this.hasUpdated||a||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,l]of this._$Ep)this[i]=l;this._$Ep=void 0}let a=this.constructor.elementProperties;if(a.size>0)for(let[i,l]of a){let{wrapped:d}=l,u=this[i];d!==!0||this._$AL.has(i)||u===void 0||this.C(i,void 0,l,u)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(a=>a.hostUpdate?.()),this.update(t)):this._$EM()}catch(a){throw e=!1,this._$EM(),a}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};x.elementStyles=[],x.shadowRootOptions={mode:"open"},x[M("elementProperties")]=new Map,x[M("finalized")]=new Map,Jt?.({ReactiveElement:x}),(J.reactiveElementVersions??=[]).push("2.1.2");var pe=globalThis,Oe=r=>r,V=pe.trustedTypes,Ie=V?V.createPolicy("lit-html",{createHTML:r=>r}):void 0,ge="$lit$",E=`lit$${Math.random().toFixed(9).slice(2)}$`,fe="?"+E,Vt=`<${fe}>`,P=document,q=()=>P.createComment(""),O=r=>r===null||typeof r!="object"&&typeof r!="function",me=Array.isArray,Ze=r=>me(r)||typeof r?.[Symbol.iterator]=="function",ue=`[ 	
\f\r]`,W=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Ue=/-->/g,Fe=/>/g,T=RegExp(`>|${ue}(?:([^\\s"'>=/]+)(${ue}*=${ue}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Be=/'/g,Je=/"/g,Ke=/^(?:script|style|textarea|title)$/i,be=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),s=be(1),fr=be(2),mr=be(3),C=Symbol.for("lit-noChange"),o=Symbol.for("lit-nothing"),Ve=new WeakMap,R=P.createTreeWalker(P,129);function Ge(r,e){if(!me(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return Ie!==void 0?Ie.createHTML(e):e}var Xe=(r,e)=>{let t=r.length-1,a=[],i,l=e===2?"<svg>":e===3?"<math>":"",d=W;for(let u=0;u<t;u++){let c=r[u],m,v,h=-1,b=0;for(;b<c.length&&(d.lastIndex=b,v=d.exec(c),v!==null);)b=d.lastIndex,d===W?v[1]==="!--"?d=Ue:v[1]!==void 0?d=Fe:v[2]!==void 0?(Ke.test(v[2])&&(i=RegExp("</"+v[2],"g")),d=T):v[3]!==void 0&&(d=T):d===T?v[0]===">"?(d=i??W,h=-1):v[1]===void 0?h=-2:(h=d.lastIndex-v[2].length,m=v[1],d=v[3]===void 0?T:v[3]==='"'?Je:Be):d===Je||d===Be?d=T:d===Ue||d===Fe?d=W:(d=T,i=void 0);let p=d===T&&r[u+1].startsWith("/>")?" ":"";l+=d===W?c+Vt:h>=0?(a.push(m),c.slice(0,h)+ge+c.slice(h)+E+p):c+E+(h===-2?u:p)}return[Ge(r,l+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),a]},I=class r{constructor({strings:e,_$litType$:t},a){let i;this.parts=[];let l=0,d=0,u=e.length-1,c=this.parts,[m,v]=Xe(e,t);if(this.el=r.createElement(m,a),R.currentNode=this.el.content,t===2||t===3){let h=this.el.content.firstChild;h.replaceWith(...h.childNodes)}for(;(i=R.nextNode())!==null&&c.length<u;){if(i.nodeType===1){if(i.hasAttributes())for(let h of i.getAttributeNames())if(h.endsWith(ge)){let b=v[d++],p=i.getAttribute(h).split(E),w=/([.?@])?(.*)/.exec(b);c.push({type:1,index:l,name:w[2],strings:p,ctor:w[1]==="."?K:w[1]==="?"?G:w[1]==="@"?X:N}),i.removeAttribute(h)}else h.startsWith(E)&&(c.push({type:6,index:l}),i.removeAttribute(h));if(Ke.test(i.tagName)){let h=i.textContent.split(E),b=h.length-1;if(b>0){i.textContent=V?V.emptyScript:"";for(let p=0;p<b;p++)i.append(h[p],q()),R.nextNode(),c.push({type:2,index:++l});i.append(h[b],q())}}}else if(i.nodeType===8)if(i.data===fe)c.push({type:2,index:l});else{let h=-1;for(;(h=i.data.indexOf(E,h+1))!==-1;)c.push({type:7,index:l}),h+=E.length-1}l++}}static createElement(e,t){let a=P.createElement("template");return a.innerHTML=e,a}};function z(r,e,t=r,a){if(e===C)return e;let i=a!==void 0?t._$Co?.[a]:t._$Cl,l=O(e)?void 0:e._$litDirective$;return i?.constructor!==l&&(i?._$AO?.(!1),l===void 0?i=void 0:(i=new l(r),i._$AT(r,t,a)),a!==void 0?(t._$Co??=[])[a]=i:t._$Cl=i),i!==void 0&&(e=z(r,i._$AS(r,e.values),i,a)),e}var Z=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:a}=this._$AD,i=(e?.creationScope??P).importNode(t,!0);R.currentNode=i;let l=R.nextNode(),d=0,u=0,c=a[0];for(;c!==void 0;){if(d===c.index){let m;c.type===2?m=new D(l,l.nextSibling,this,e):c.type===1?m=new c.ctor(l,c.name,c.strings,this,e):c.type===6&&(m=new Q(l,this,e)),this._$AV.push(m),c=a[++u]}d!==c?.index&&(l=R.nextNode(),d++)}return R.currentNode=P,i}p(e){let t=0;for(let a of this._$AV)a!==void 0&&(a.strings!==void 0?(a._$AI(e,a,t),t+=a.strings.length-2):a._$AI(e[t])),t++}},D=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,a,i){this.type=2,this._$AH=o,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=a,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=z(this,e,t),O(e)?e===o||e==null||e===""?(this._$AH!==o&&this._$AR(),this._$AH=o):e!==this._$AH&&e!==C&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Ze(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==o&&O(this._$AH)?this._$AA.nextSibling.data=e:this.T(P.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:a}=e,i=typeof a=="number"?this._$AC(e):(a.el===void 0&&(a.el=I.createElement(Ge(a.h,a.h[0]),this.options)),a);if(this._$AH?._$AD===i)this._$AH.p(t);else{let l=new Z(i,this),d=l.u(this.options);l.p(t),this.T(d),this._$AH=l}}_$AC(e){let t=Ve.get(e.strings);return t===void 0&&Ve.set(e.strings,t=new I(e)),t}k(e){me(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,a,i=0;for(let l of e)i===t.length?t.push(a=new r(this.O(q()),this.O(q()),this,this.options)):a=t[i],a._$AI(l),i++;i<t.length&&(this._$AR(a&&a._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let a=Oe(e).nextSibling;Oe(e).remove(),e=a}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},N=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,a,i,l){this.type=1,this._$AH=o,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=l,a.length>2||a[0]!==""||a[1]!==""?(this._$AH=Array(a.length-1).fill(new String),this.strings=a):this._$AH=o}_$AI(e,t=this,a,i){let l=this.strings,d=!1;if(l===void 0)e=z(this,e,t,0),d=!O(e)||e!==this._$AH&&e!==C,d&&(this._$AH=e);else{let u=e,c,m;for(e=l[0],c=0;c<l.length-1;c++)m=z(this,u[a+c],t,c),m===C&&(m=this._$AH[c]),d||=!O(m)||m!==this._$AH[c],m===o?e=o:e!==o&&(e+=(m??"")+l[c+1]),this._$AH[c]=m}d&&!i&&this.j(e)}j(e){e===o?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},K=class extends N{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===o?void 0:e}},G=class extends N{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==o)}},X=class extends N{constructor(e,t,a,i,l){super(e,t,a,i,l),this.type=5}_$AI(e,t=this){if((e=z(this,e,t,0)??o)===C)return;let a=this._$AH,i=e===o&&a!==o||e.capture!==a.capture||e.once!==a.once||e.passive!==a.passive,l=e!==o&&(a===o||i);i&&this.element.removeEventListener(this.name,this,a),l&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Q=class{constructor(e,t,a){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=a}get _$AU(){return this._$AM._$AU}_$AI(e){z(this,e)}},Qe={M:ge,P:E,A:fe,C:1,L:Xe,R:Z,D:Ze,V:z,I:D,H:N,N:G,U:X,B:K,F:Q},Zt=pe.litHtmlPolyfillSupport;Zt?.(I,D),(pe.litHtmlVersions??=[]).push("3.3.3");var Ye=(r,e,t)=>{let a=t?.renderBefore??e,i=a._$litPart$;if(i===void 0){let l=t?.renderBefore??null;a._$litPart$=i=new D(e.insertBefore(q(),l),l,void 0,t??{})}return i._$AI(r),i};var ve=globalThis,f=class extends x{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Ye(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return C}};f._$litElement$=!0,f.finalized=!0,ve.litElementHydrateSupport?.({LitElement:f});var Kt=ve.litElementPolyfillSupport;Kt?.({LitElement:f});(ve.litElementVersions??=[]).push("4.2.2");var et={"common.cancel":"Abbrechen","common.sending":"Wird gesendet …","common.approve":"Freigeben","common.deny":"Ablehnen","common.by":"von {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Feld","common.label.application":"Anwendung","common.label.client":"Client","common.label.tool":"Tool","common.label.profile":"Profil","common.label.rules":"Regeln","common.label.area":"Bereich","common.label.entity":"Entität","common.label.waiting_since":"Wartet seit","common.error.status":"Der Server antwortete mit {status}.","app.card.approvals":"Wartet auf Freigabe","app.card.clients":"Anwendungen","app.card.rules":"Regeln","app.card.in_force":"Geltende Regeln","app.card.what_if":"Was wäre, wenn","app.card.written":"Was ha-airlock geschrieben hat, das wirkt","app.card.changes":"Konfigurationsänderungen","app.card.audit":"Audit-Protokoll","app.label.state":"Zustand","app.label.version":"Version","app.label.rules_broken":"Regeln defekt","app.label.page":"Seite","app.label.language":"Sprache","app.language.browser":"Wie der Browser","app.language.en":"English","app.language.de":"Deutsch","app.state.halted":"Angehalten: Jeder Tool-Aufruf wird abgelehnt","app.state.running":"Läuft","app.button.halt":"Alle Tool-Aufrufe anhalten","app.button.release":"Fortsetzen","app.button.release_confirm":"Zum Fortsetzen erneut drücken: Tools laufen wieder","cell.no_rule":"keine Regel","cell.raised":"verschärft","cell.stop":"Stopp: {stop}","audit.broken.title":"Das Audit-Protokoll ist nicht intakt.","audit.broken.detail":"{reason}. Die Einträge unten sind die vor dem Bruch.","audit.intact":"Die Kette ist für alle {count} Einträge intakt, und die Datei endet mit der letzten Zeile, die dieser Server geschrieben hat.","audit.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. Argumente werden wie aufgezeichnet angezeigt, nach der Schwärzung, und hier gekürzt; die Datei enthält sie vollständig.","audit.button.reload":"Neu laden","audit.button.newest":"Neueste","audit.button.older":"Ältere Einträge","audit.column.time":"Zeit","audit.column.event":"Ereignis","audit.column.tool":"Tool","audit.column.decision":"Entscheidung","audit.column.result":"Ergebnis","audit.empty":"Noch nichts aufgezeichnet.","audit.empty_older":"Kein älterer Eintrag.","audit.omitted":"{count} ausgelassen","audit.duration":"{ms} ms","changes.done":"Rückgängig gemacht. Das Objekt ist wieder so wie vor der Änderung.","changes.empty":"Über ha-airlock wurde keine Konfiguration geändert.","changes.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. „Nachher“ ist das, was Home Assistant nach der Änderung enthielt, von ha-airlock zurückgelesen. Rückgängig machen schreibt „Vorher“ zurück, und nur, wenn das Objekt noch so ist, wie „Nachher“ es zeigt; das wird beim Drücken geprüft.","changes.title.created":"{what} erstellt","changes.title.deleted":"{what} gelöscht","changes.title.changed":"{what} geändert","changes.not_made":"— nicht ausgeführt: {reason}","changes.unconfirmed":"— geschrieben, aber nicht bestätigt: {reason}","changes.undone":"— rückgängig gemacht","changes.details":"Vorher und nachher","changes.column.before":"Vorher","changes.column.after":"Nachher","changes.button.undo":"Rückgängig machen","changes.button.undoing":"Wird rückgängig gemacht …","approvals.done.approved":"Freigegeben. Der Aufruf läuft, wenn die Anwendung ihn wiederholt.","approvals.done.denied":"Abgelehnt. Der Aufruf läuft nicht.","approvals.empty":"Kein Aufruf wartet.","approvals.label.state_now":"Zustand jetzt","approvals.label.decided_by":"Entschieden durch","approvals.use.control":"zum Schalten","approvals.use.read":"zum Lesen","approvals.state_unknown":"unbekannt","approvals.verb.creates":"Erstellt","approvals.verb.deletes":"Löscht","approvals.verb.changes":"Ändert","approvals.label.requested_by":"Angefragt von","approvals.label.arguments":"Argumente","approvals.column.now":"Jetzt","approvals.column.after":"Nachher","approvals.note.creation":"Dieses Objekt ist neu: Jeder Wert in der Tabelle wurde von der Anwendung gewählt.","approvals.note.deletion":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.update":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen; die Spalte „Nachher“ ist das, was die Anwendung verlangt. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.summary":"Die fett gedruckte Zeile hat ha-airlock aus den Argumenten geschrieben, nicht die Anwendung. Die Freigabe gilt für genau diesen Aufruf, einmal.","clients.done.approved":"Mit dem Profil {profile} freigegeben. Die Anwendung fährt von selbst fort.","clients.done.denied":"Abgelehnt. Die Anwendung wird darüber informiert.","clients.done.revoked":"Zugriff widerrufen. Die Tokens der Anwendung funktionieren nicht mehr.","clients.waiting.heading":"Wartet auf Freigabe","clients.waiting.empty":"Keine Anwendung wartet.","clients.label.identified_by":"Erkannt an","clients.label.answer_to":"Antwort geht an","clients.loopback":"— eine Adresse auf dem Computer, auf dem die Anwendung läuft. Jedes Programm auf diesem Computer kann sich als diese Anwendung ausgeben.","clients.note.approve_only":"Nur freigeben, wenn dies gerade eben selbst gestartet wurde und der Code oben derselbe ist, den der Browser anzeigt.","clients.profile.choose":"auswählen …","clients.approved.heading":"Freigegeben","clients.approved.empty":"Keine Anwendung ist freigegeben.","clients.label.approved":"Freigegeben","clients.label.last_used":"Zuletzt verwendet","clients.revoke.confirm":"Diesen Zugriff widerrufen? Die Tokens der Anwendung funktionieren sofort nicht mehr.","clients.button.revoke":"Widerrufen","clients.button.revoke_access":"Zugriff widerrufen","rules.summary":"{name} ({id}): {effect} {classes} für {whom}","rules.summary.off":"{summary}, ausgeschaltet","rules.whom.client":"Client {client}","rules.whom.profile":"Profil {profile}","rules.whom.every":"jeden Client","rules.done.applied":"Angewendet: {count} Regeln gelten, im Audit-Protokoll aufgezeichnet.","rules.done.accepted":"Akzeptiert: Die gespeicherten Regeln gelten wieder, und die Annahme ist aufgezeichnet.","rules.done.reset":"Zurückgesetzt: Die einzige Regel ist „{name}“, und das Zurücksetzen ist aufgezeichnet.","rules.preset.not_json":"Der Entwurf ist kein JSON; vor dem Hinzufügen einer Vorlage korrigieren.","rules.preset.no_list":"Der Entwurf enthält keine Liste von Regeln; vor dem Hinzufügen einer Vorlage korrigieren.","rules.preset.added":"„{name}“ ist dem Entwurf hinzugefügt. Den Entwurf prüfen, um zu sehen, was er ändert, und dann anwenden.","rules.broken.title":"Jeder Tool-Aufruf wird abgelehnt.","rules.broken.acceptable":"Unten stehen die gespeicherten Regeln, wie sie gelten würden. Nur akzeptieren, wenn bekannt ist, wer sie geändert hat und warum.","rules.button.accept":"Diese Regeln akzeptieren","rules.button.accept_confirm":"Zum Akzeptieren erneut drücken: Diese Regeln entscheiden jeden Aufruf","rules.broken.unusable":"Die gespeicherte Datei ist nicht verwendbar und kann daher nicht akzeptiert werden. Sie lautet:","rules.button.reset":"Auf „{name}“ zurücksetzen","rules.button.reset_confirm":"Zum Zurücksetzen erneut drücken: Nur „{name}“ bleibt","rules.in_force":"{count} Regeln gelten. Sie entscheiden jeden Tool-Aufruf, mit der strengsten zutreffenden Wirkung; ein Aufruf, auf den keine Regel zutrifft, wird abgelehnt, und eine Liste lässt weg, was keine Regel erlaubt. Eine Konfigurationsänderung wartet immer auf Freigabe.","rules.label.draft":"Entwurf (die Regeln als JSON)","rules.button.check":"Prüfen","rules.button.apply":"Anwenden","rules.button.apply_confirm":"Zum Anwenden erneut drücken: Dies lockert die Regeln","rules.button.discard":"Entwurf verwerfen","rules.button.reread":"Regeln neu lesen","rules.note.apply":"Anwenden wird angeboten, sobald der Entwurf geprüft ist, und nur für den geprüften Text. Hash der geltenden Regeln:","rules.invalid":"Der Entwurf kann nicht angewendet werden: {error}","rules.checked.heading":"Was der Entwurf ändert","rules.checked.edited":"Der Entwurf wurde nach der Prüfung bearbeitet. Erneut prüfen.","rules.checked.stale":"Die geltenden Regeln haben sich geändert, seit diese Seite sie gelesen hat. Den Entwurf verwerfen oder kopieren und von den geltenden Regeln ausgehen.","rules.checked.loosens":"Dieser Entwurf lockert die Regeln: Er lässt Aufrufe laufen, die jetzt abgelehnt werden oder warten.","rules.checked.none":"Keine Regel ändert sich.","rules.checked.added":"Hinzugefügt:","rules.checked.removed":"Entfernt:","rules.checked.changed":"Geändert:","rules.checked.line_loosens":"— lockert","rules.effects.unread":"Was er für jede Entität ändert, konnte nicht gelesen werden: Home Assistant war nicht lesbar: {reason}. Die Regeln oben werden trotzdem verglichen.","rules.effects.none":"Für die freigegebenen Anwendungen wird keine Entität anders entschieden.","rules.effects.some":"Für die freigegebenen Anwendungen werden diese Entitäten anders entschieden:","rules.effects.column.class":"Klasse","rules.effects.column.from":"Von","rules.effects.column.to":"Zu","rules.effects.column.entities":"Entitäten","rules.effects.more":"{count}: {examples} und {more} weitere","rules.effects.note":"Tools, die keine Entität nennen, werden nur anhand der Regeln oben verglichen.","rules.presets.heading":"Vorlagen","rules.presets.note":"Eine Vorlage wird dem Entwurf hinzugefügt; den Entwurf prüfen und anwenden, damit sie gilt.","rules.presets.add":"Zum Entwurf hinzufügen","in_force.no_client":"Noch ist kein MCP-Client freigegeben, daher gelten für keinen Regeln.","in_force.label.domain":"Domain","in_force.placeholder.area":"Bereichs-ID","in_force.placeholder.domain":"Domain","in_force.button.show":"Anzeigen","in_force.loading":"Wird geladen …","in_force.label.list_tools":"Listen-Tools","in_force.no_entity":"Keine Entität trifft zu.","in_force.label.in_registry":"Registriert","in_force.yes":"ja","in_force.no":"nein","in_force.label.devices":"Geräte","in_force.label.floor":"Etage","in_force.label.labels":"Labels","in_force.label.device_class":"Geräteklasse","in_force.label.integration":"Integration","in_force.label.entity_category":"Entitätskategorie","in_force.no_rule":"Keine Regel trifft zu.","what_if.no_client":"Noch ist kein MCP-Client freigegeben, daher lässt sich kein Aufruf durchspielen.","what_if.intro":"Was ha-airlock mit einem Aufruf tun würde, nach den geltenden Regeln und Home Assistant, wie es jetzt ist. Nichts läuft, nichts wird angefragt und nichts wird aufgezeichnet.","what_if.label.arguments":"Argumente (JSON)","what_if.button.foresee":"Durchspielen","what_if.not_json":"Die Argumente sind kein JSON.","what_if.asking":"Wird abgefragt …","what_if.outcome.refused":"Abgelehnt, bevor er läuft.","what_if.outcome.filtered":"Läuft; danach entscheidet der Filter jedes Element, die Regeln oben sagen also nur, dass die Liste läuft.","what_if.outcome.approval":"Wartet auf die Freigabe durch den Besitzer auf dieser Seite.","what_if.outcome.runs":"Läuft.","what_if.label.kill_switch":"Not-Aus","what_if.halted":"Aktiv: Der Aufruf wird allein deshalb abgelehnt. Unten steht, worauf er trifft, sobald fortgesetzt wird.","what_if.label.decision":"Entscheidung","what_if.label.outcome":"Ergebnis","what_if.label.record":"Eintrag","what_if.label.changes":"Ändert","common.error.detail":"{message} Ursache: {detail}","error.request.too_large":"Die Anfrage ist zu groß.","error.request.shape":"Diese Anfrage nimmt der Pfad nicht an.","error.request.not_json":"Die Anfrage muss JSON sein.","error.request.not_administrator":"Nur ein Administrator von Home Assistant kann ha-airlock verwalten.","error.request.page_out_of_date":"Die Seite ist veraltet. Öffne ha-airlock erneut.","error.answer_not_encoded":"Die Antwort konnte nicht kodiert werden.","error.home_assistant_unread":"Home Assistant konnte nicht gelesen werden.","error.audit.record_number":"Das ist keine Eintragsnummer.","error.audit.unread":"Das Audit-Protokoll konnte nicht gelesen werden.","error.changes.unnamed":"Nenne die Änderung.","error.changes.unknown":"Das Journal enthält keine solche Änderung.","error.changes.undone":"Nicht rückgängig gemacht: Die Änderung wurde bereits rückgängig gemacht.","error.changes.not_made":"Nicht rückgängig gemacht: Die Änderung wurde nicht ausgeführt; es gibt nichts rückgängig zu machen.","error.changes.not_undoable":"Nicht rückgängig gemacht: Diese Änderung kann dieser Server nicht rückgängig machen.","error.changes.changed_since":"Nicht rückgängig gemacht: Das Objekt hat sich seitdem geändert.","error.changes.rule_label":"Nicht rückgängig gemacht: Das Objekt ist ein Label, das die Regeln des Besitzers nennen; ha-airlock ändert es nicht.","error.changes.failed":"Das Rückgängigmachen meldete ein Problem.","error.decision_unrecorded":"Die Entscheidung konnte nicht aufgezeichnet werden und ist nicht wirksam geworden.","error.approvals.unnamed":"Nenne den Aufruf und die Entscheidung.","error.approvals.gone":"Dieser Aufruf ist abgelaufen oder wurde bereits entschieden.","error.clients.unnamed":"Nenne die Anfrage und die Entscheidung.","error.clients.profile":"Wähle das Profil, mit dem die Anwendung freigegeben wird.","error.clients.gone":"Diese Anfrage ist abgelaufen oder wurde bereits entschieden.","error.clients.grant_unnamed":"Nenne die Freigabe, die widerrufen werden soll.","error.clients.grant_gone":"Diese Anwendung ist nicht mehr freigegeben.","error.clients.revoke_unsaved":"Der Zugriff ist jetzt beendet, aber die Änderung konnte nicht gespeichert werden. Startet ha-airlock neu, bevor es seine Freigaben das nächste Mal speichert, kann die Anwendung ihren Zugriff zurückerhalten: Prüfe das Protokoll der App und sieh dir diese Liste nach einem Neustart an.","error.in_force.client_unnamed":"Nenne den Client, für den die Regeln gezeigt werden sollen.","error.in_force.client_unknown":"Kein freigegebener Client hat diese ID.","error.in_force.client_profiles":"Der Client hat Freigaben mit verschiedenen Profilen; widerrufe alle bis auf eine.","error.in_force.entity_shape":"Das ist keine Entitäts-ID.","error.in_force.entity_unknown":"Home Assistant kennt diese Entität nicht.","error.rules.not_in_force":"ha-airlock lehnt jeden Aufruf ab: Seine Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.too_long":"Die Regeln sind länger als {limit} Bytes.","error.rules.stale_draft":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Prüfe den Entwurf erneut.","error.rules.stale":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Sieh sie dir erneut an.","error.rules.invalid":"Nichts geändert: Die Regeln sind nicht gültig.","error.rules.not_checked":"Nichts geändert: Der Entwurf wurde nicht gegen die geltenden Regeln geprüft. Prüfe ihn erneut.","error.rules.loosen":"Nichts geändert: Der Entwurf lockert die Regeln. Prüfe ihn und sieh dir zuerst an, was er öffnet.","error.rules.shown_unnamed":"Nenne die Regeln, die gezeigt wurden.","error.rules.in_order":"Nichts geändert: Die gespeicherten Regeln sind in Ordnung.","error.rules.broken":"Nichts geändert: Die gespeicherten Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.failed":"Die Regeln meldeten ein Problem.","error.halt.unnamed":"Sag, ob angehalten oder fortgesetzt werden soll.","error.halt.engaged_unrecorded":"Jetzt angehalten, aber das konnte nicht aufgezeichnet oder gespeichert werden: Ein Neustart kann es aufheben. Prüfe das Protokoll der App.","error.halt.release_unrecorded":"Weiter angehalten: Das Fortsetzen konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App und setze dann erneut fort.","error.halt.press_unrecorded":"Nicht angehalten, aber der Druck konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.preferences.language_unknown":"Wähle Englisch, Deutsch oder die Sprache des Browsers.","error.preferences.unstored":"Die Wahl konnte nicht gespeichert werden. Prüfe das Protokoll der App.","error.what_if.shape":"Die Anfrage ist kein Was-wäre-wenn: Sende Client, Tool und Argumente.","error.what_if.tool_unnamed":"Nenne das Tool.","error.what_if.arguments_not_object":"Die Argumente müssen ein JSON-Objekt sein.","notice.policy_file":"Die Richtliniendatei {path} wird nicht mehr gelesen: Die Regeln auf dieser Seite entscheiden, was eine Anwendung darf. Entferne die Datei, sobald deine Regeln stehen.","stop.unauthenticated":"der Aufrufer ist nicht angemeldet","stop.halted":"der Not-Aus ist aktiv","stop.rate_limited":"der Client hat zu viele Aufrufe gesendet","stop.rules_broken":"die Regeln sind nicht die zuletzt aufgezeichneten","stop.unknown_tool":"dieses Tool gibt es nicht","stop.undeclared_change":"das Tool erklärt nicht, was es ändert","stop.undeclared_action":"das Tool erklärt nicht, was es tut","stop.undeclared_endpoint":"das Tool wollte Home Assistant eine Anfrage senden, die es nicht erklärt","stop.undeclared_subjects":"das Tool erklärt nicht, worum es geht","stop.own_app_unknown":"die eigenen Entitäten der App lassen sich nicht unterscheiden","stop.own_app":"die Entität gehört zur App von ha-airlock selbst","stop.forwards":"die Entität wirkt beim Steuern auf andere Entitäten","stop.invalid_arguments":"die Argumente sind nicht gültig","stop.unresolved":"die Betroffenen konnten nicht gelesen werden","stop.shape_mismatch":"das Ergebnis hat nicht die erklärte Form","stop.filtered":"die Regeln haben Einträge der Liste ausgelassen","stop.too_large":"die Änderung ist zu groß, um sie dem Besitzer vorzulegen","stop.rule_label":"die Änderung betrifft ein Label, das die Regeln des Besitzers nennen, oder ein solches Label lässt sich nicht prüfen","stop.content_unchecked":"ha-airlock kann nicht lesen, was diese Konfiguration tun würde","stop.content_refused":"die Konfiguration enthält etwas, das ha-airlock nicht schreibt","stop.lock_minimum":"die Konfiguration nennt ein Schloss, eine Alarmanlage oder ein Garagen-, Tür- oder Tor-Cover","stop.unknown_entity":"die Konfiguration nennt eine Entität, die Home Assistant nicht kennt","stop.undo":"ein Rückgängigmachen","written.note":"Szenen, Skripte und Automationen, die ha-airlock geschrieben hat und die noch stehen, jeweils gegen die geltenden Regeln geprüft, wie ein erneutes Schreiben geprüft würde. Eine Markierung ändert nichts in Home Assistant: Was geschrieben wurde, läuft, bis du es rückgängig machst oder änderst.","written.empty":"ha-airlock hat keine Szene, kein Skript und keine Automation geschrieben, die noch steht.","written.title":"{kind} {what}","written.state.allowed":"von den geltenden Regeln erlaubt","written.state.flagged":"markiert: die geltenden Regeln würden es verweigern","written.state.undecided":"nicht entschieden","written.state.gone":"weg: Home Assistant enthält es nicht mehr","written.denied":"verweigert durch {rules}","written.no_rule":"keine Regel erlaubt es","written.at":"bei {place}","written.object_unknown":"Seine Entität ist nie bekannt geworden; sein Inhalt wurde entschieden, das Objekt selbst nicht.","written.changed_since":"In Home Assistant geändert, seit ha-airlock es geschrieben hat; ein Rückgängigmachen würde verweigert.","written.details":"Wie geschrieben und wie es jetzt ist","written.column.written":"Wie geschrieben","written.column.now":"Jetzt","written.load":"Erneut prüfen","stop.client_unknown":"die Anwendung, die es geschrieben hat, ist nicht mehr zugelassen"};var we={"common.cancel":"Cancel","common.sending":"Sending …","common.approve":"Approve","common.deny":"Deny","common.by":"by {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Field","common.label.application":"Application","common.label.client":"Client","common.label.tool":"Tool","common.label.profile":"Profile","common.label.rules":"Rules","common.label.area":"Area","common.label.entity":"Entity","common.label.waiting_since":"Waiting since","common.error.status":"The server answered {status}.","app.card.approvals":"Waiting for your approval","app.card.clients":"Applications","app.card.rules":"Rules","app.card.in_force":"Rules in force","app.card.what_if":"What if","app.card.written":"What ha-airlock wrote that acts","app.card.changes":"Configuration changes","app.card.audit":"Audit log","app.label.state":"State","app.label.version":"Version","app.label.rules_broken":"Rules broken","app.label.page":"Page","app.label.language":"Language","app.language.browser":"As the browser","app.language.en":"English","app.language.de":"Deutsch","app.state.halted":"Halted: every tool call is refused","app.state.running":"Running","app.button.halt":"Halt all tool calls","app.button.release":"Release","app.button.release_confirm":"Press again to release: tools run again","cell.no_rule":"no rule","cell.raised":"raised","cell.stop":"stop: {stop}","audit.broken.title":"The audit log is not intact.","audit.broken.detail":"{reason}. The records below are the ones before the break.","audit.intact":"The chain holds for all {count} records, and the file ends with the last line this server wrote.","audit.note":"Times are shown in this browser's time zone; point at one to see it in UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in full.","audit.button.reload":"Reload","audit.button.newest":"Newest","audit.button.older":"Older records","audit.column.time":"Time","audit.column.event":"Event","audit.column.tool":"Tool","audit.column.decision":"Decision","audit.column.result":"Result","audit.empty":"Nothing is recorded yet.","audit.empty_older":"No older record.","audit.omitted":"{count} omitted","audit.duration":"{ms} ms","changes.done":"Undone. The object is as it was before the change.","changes.empty":"No configuration was changed through ha-airlock.","changes.note":`Times are shown in this browser's time zone; point at one to see it in UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.`,"changes.title.created":"Created {what}","changes.title.deleted":"Deleted {what}","changes.title.changed":"Changed {what}","changes.not_made":"— not made: {reason}","changes.unconfirmed":"— written, but not confirmed: {reason}","changes.undone":"— undone","changes.details":"Before and after","changes.column.before":"Before","changes.column.after":"After","changes.button.undo":"Undo","changes.button.undoing":"Undoing …","approvals.done.approved":"Approved. The call runs when the application repeats it.","approvals.done.denied":"Denied. The call does not run.","approvals.empty":"No call is waiting.","approvals.label.state_now":"State now","approvals.label.decided_by":"Decided by","approvals.use.control":"to switch it","approvals.use.read":"to read it","approvals.state_unknown":"not known","approvals.verb.creates":"Creates","approvals.verb.deletes":"Deletes","approvals.verb.changes":"Changes","approvals.label.requested_by":"Requested by","approvals.label.arguments":"Arguments","approvals.column.now":"Now","approvals.column.after":"After","approvals.note.creation":"This object is new: every value in the table was chosen by the application.","approvals.note.deletion":'The column "Now" was read from Home Assistant by ha-airlock. If the object changes before the call runs, the approval does not apply.',"approvals.note.update":'The column "Now" was read from Home Assistant by ha-airlock; the column "After" is what the application asks for. If the object changes before the call runs, the approval does not apply.',"approvals.note.summary":"The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for exactly this call, once.","clients.done.approved":"Approved with the profile {profile}. The application continues on its own.","clients.done.denied":"Denied. The application is told so.","clients.done.revoked":"Access revoked. The application's tokens no longer work.","clients.waiting.heading":"Waiting for your approval","clients.waiting.empty":"No application is waiting.","clients.label.identified_by":"Identified by","clients.label.answer_to":"Answer goes to","clients.loopback":"— an address on the computer running the application. Any program on that computer can claim to be this application.","clients.note.approve_only":"Approve only if you started this yourself just now and the code above is the one your browser shows.","clients.profile.choose":"choose …","clients.approved.heading":"Approved","clients.approved.empty":"No application is approved.","clients.label.approved":"Approved","clients.label.last_used":"Last used","clients.revoke.confirm":"Revoke this access? The application's tokens stop working at once.","clients.button.revoke":"Revoke","clients.button.revoke_access":"Revoke access","rules.summary":"{name} ({id}): {effect} {classes} for {whom}","rules.summary.off":"{summary}, switched off","rules.whom.client":"client {client}","rules.whom.profile":"profile {profile}","rules.whom.every":"every client","rules.done.applied":"Applied: {count} rules are in force, recorded in the audit log.","rules.done.accepted":"Accepted: the stored rules are in force again, and your acceptance is recorded.","rules.done.reset":'Reset: the only rule is "{name}", and the reset is recorded.',"rules.preset.not_json":"The draft is not JSON; correct it before adding a preset.","rules.preset.no_list":"The draft holds no list of rules; correct it before adding a preset.","rules.preset.added":'"{name}" is added to the draft. Check it to see what it changes, then apply it.',"rules.broken.title":"Every tool call is refused.","rules.broken.acceptable":"Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.","rules.button.accept":"Accept these rules","rules.button.accept_confirm":"Press again to accept: these rules decide every call","rules.broken.unusable":"The stored file cannot be used, so it cannot be accepted. It reads:","rules.button.reset":'Reset to "{name}"',"rules.button.reset_confirm":'Press again to reset: only "{name}" stays',"rules.in_force":"{count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits for approval.","rules.label.draft":"Draft (the rules as JSON)","rules.button.check":"Check","rules.button.apply":"Apply","rules.button.apply_confirm":"Press again to apply: this loosens the rules","rules.button.discard":"Discard the draft","rules.button.reread":"Read the rules again","rules.note.apply":"Apply is offered once the draft is checked, and only for the text that was checked. Hash of the rules in force:","rules.invalid":"The draft cannot be applied: {error}","rules.checked.heading":"What the draft changes","rules.checked.edited":"The draft was edited after the check. Check it again.","rules.checked.stale":"The rules in force changed since this page read them. Discard the draft or copy it, and start from the rules in force.","rules.checked.loosens":"This draft loosens the rules: it lets calls run that are refused or wait now.","rules.checked.none":"No rule changes.","rules.checked.added":"Added:","rules.checked.removed":"Removed:","rules.checked.changed":"Changed:","rules.checked.line_loosens":"— loosens","rules.effects.unread":"What it changes for each entity could not be read: Home Assistant could not be read: {reason}. The rules above are compared all the same.","rules.effects.none":"For the approved applications, no entity is decided otherwise.","rules.effects.some":"For the approved applications, these entities are decided otherwise:","rules.effects.column.class":"Class","rules.effects.column.from":"From","rules.effects.column.to":"To","rules.effects.column.entities":"Entities","rules.effects.more":"{count}: {examples} and {more} more","rules.effects.note":"Tools that name no entity are compared by the rules above only.","rules.presets.heading":"Presets","rules.presets.note":"A preset is added to the draft; check the draft and apply it to put it in force.","rules.presets.add":"Add to the draft","in_force.no_client":"No MCP client is approved yet, so no rules apply to one.","in_force.label.domain":"Domain","in_force.placeholder.area":"area id","in_force.placeholder.domain":"domain","in_force.button.show":"Show","in_force.loading":"Loading …","in_force.label.list_tools":"List tools","in_force.no_entity":"No entity matches.","in_force.label.in_registry":"In registry","in_force.yes":"yes","in_force.no":"no","in_force.label.devices":"Devices","in_force.label.floor":"Floor","in_force.label.labels":"Labels","in_force.label.device_class":"Device class","in_force.label.integration":"Integration","in_force.label.entity_category":"Entity category","in_force.no_rule":"No rule matches.","what_if.no_client":"No MCP client is approved yet, so no call can be foreseen.","what_if.intro":"What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now. Nothing runs, nothing is asked for and nothing is recorded.","what_if.label.arguments":"Arguments (JSON)","what_if.button.foresee":"Foresee","what_if.not_json":"The arguments are not JSON.","what_if.asking":"Asking …","what_if.outcome.refused":"Refused before it runs.","what_if.outcome.filtered":"Runs; the filter then decides each item, so the rules above say only that the list runs.","what_if.outcome.approval":"Waits for the owner's approval in this page.","what_if.outcome.runs":"Runs.","what_if.label.kill_switch":"Kill switch","what_if.halted":"Engaged: the call is refused for that alone. Below is what it meets once released.","what_if.label.decision":"Decision","what_if.label.outcome":"Outcome","what_if.label.record":"Record","what_if.label.changes":"Changes","common.error.detail":"{message} Cause: {detail}","error.request.too_large":"The request is too large.","error.request.shape":"The request is not one this route takes.","error.request.not_json":"The request must be JSON.","error.request.not_administrator":"Only a Home Assistant administrator can manage ha-airlock.","error.request.page_out_of_date":"The page is out of date. Open ha-airlock again.","error.answer_not_encoded":"The answer could not be encoded.","error.home_assistant_unread":"Home Assistant could not be read.","error.audit.record_number":"That is not a record number.","error.audit.unread":"The audit log could not be read.","error.changes.unnamed":"Name the change.","error.changes.unknown":"The journal holds no such change.","error.changes.undone":"Not undone: the change was undone already.","error.changes.not_made":"Not undone: the change was not made; there is nothing to undo.","error.changes.not_undoable":"Not undone: this change cannot be undone by this server.","error.changes.changed_since":"Not undone: the object has changed since.","error.changes.rule_label":"Not undone: the object is a label the owner's rules name, which ha-airlock does not change.","error.changes.failed":"The undo reported a problem.","error.decision_unrecorded":"The decision could not be recorded and did not take effect.","error.approvals.unnamed":"Name the call and the decision.","error.approvals.gone":"That call has expired or was already decided.","error.clients.unnamed":"Name the request and the decision.","error.clients.profile":"Choose the profile the application is approved with.","error.clients.gone":"That request has expired or was already decided.","error.clients.grant_unnamed":"Name the grant to revoke.","error.clients.grant_gone":"That application is not approved any more.","error.clients.revoke_unsaved":"Access ended now, but the change could not be saved. If ha-airlock restarts before it next saves its grants, the application may get its access back: check the App's log, and look at this list after a restart.","error.in_force.client_unnamed":"Name the client to show the rules for.","error.in_force.client_unknown":"No approved client has that id.","error.in_force.client_profiles":"The client holds grants of different profiles; revoke all but one.","error.in_force.entity_shape":"That is not an entity id.","error.in_force.entity_unknown":"Home Assistant does not know that entity.","error.rules.not_in_force":"ha-airlock refuses every call: its rules are not the ones last recorded.","error.rules.too_long":"The rules are longer than {limit} bytes.","error.rules.stale_draft":"Nothing changed: the rules changed since they were shown. Check the draft again.","error.rules.stale":"Nothing changed: the rules changed since they were shown. Look at them again.","error.rules.invalid":"Nothing changed: the rules are not valid.","error.rules.not_checked":"Nothing changed: the draft was not checked against the rules in force. Check it again.","error.rules.loosen":"Nothing changed: the draft loosens the rules. Check it and look at what it opens first.","error.rules.shown_unnamed":"Name the rules that were shown.","error.rules.in_order":"Nothing changed: the stored rules are in order.","error.rules.broken":"Nothing changed: the stored rules are not the ones last recorded.","error.rules.failed":"The rules reported a problem.","error.halt.unnamed":"Say whether to halt or to release.","error.halt.engaged_unrecorded":"Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.","error.halt.release_unrecorded":"Still halted: the release could not be recorded or stored. Check the App's log, then release again.","error.halt.press_unrecorded":"Not halted, but the press could not be recorded or stored. Check the App's log.","error.preferences.language_unknown":"Choose English, German or the browser's language.","error.preferences.unstored":"The choice could not be stored. Check the App's log.","error.what_if.shape":"The request is not a what-if: send client, tool and arguments.","error.what_if.tool_unnamed":"Name the tool.","error.what_if.arguments_not_object":"The arguments must be a JSON object.","notice.policy_file":"The policy file {path} is no longer read: the rules on this page decide what an application may do. Remove the file once your rules are set.","stop.unauthenticated":"the caller is not authenticated","stop.halted":"the kill switch is engaged","stop.rate_limited":"the client sent too many calls","stop.rules_broken":"the rules are not the ones last recorded","stop.unknown_tool":"there is no such tool","stop.undeclared_change":"the tool does not declare what it changes","stop.undeclared_action":"the tool does not declare what it does","stop.undeclared_endpoint":"the tool tried to send Home Assistant a request it does not declare","stop.undeclared_subjects":"the tool does not declare what it is about","stop.own_app_unknown":"the App's own entities cannot be told apart","stop.own_app":"the entity belongs to ha-airlock's own App","stop.forwards":"the entity acts on other entities when it is controlled","stop.invalid_arguments":"the arguments are not valid","stop.unresolved":"the subjects could not be read","stop.shape_mismatch":"the result does not have the declared shape","stop.filtered":"the rules left items of the list out","stop.too_large":"the change is too large to put before the owner","stop.rule_label":"the change touches a label the owner's rules name, or such a label cannot be checked","stop.content_unchecked":"ha-airlock cannot read what this configuration would do","stop.content_refused":"the configuration holds something ha-airlock does not write","stop.lock_minimum":"the configuration names a lock, an alarm panel, or a garage, door or gate cover","stop.unknown_entity":"the configuration names an entity Home Assistant does not know","stop.undo":"an undo","written.note":"Scenes, scripts and automations ha-airlock wrote that still stand, each checked against the rules in force as a repeated write of it would be. A flag changes nothing in Home Assistant: what was written runs until you undo or change it.","written.empty":"ha-airlock wrote no scene, script or automation that still stands.","written.title":"{kind} {what}","written.state.allowed":"allowed by the rules in force","written.state.flagged":"flagged: the rules in force would refuse it","written.state.undecided":"not decided","written.state.gone":"gone: Home Assistant no longer holds it","written.denied":"denied by {rules}","written.no_rule":"no rule allows it","written.at":"at {place}","written.object_unknown":"Its entity was never learned; its content was decided, the object itself was not.","written.changed_since":"Changed in Home Assistant since ha-airlock wrote it; an undo would be refused.","written.details":"As written and as it is now","written.column.written":"As written","written.column.now":"Now","written.load":"Check again","stop.client_unknown":"the application that wrote it is no longer approved"};var tt=(document.documentElement.lang||"").toLowerCase().split("-")[0]==="de"?"de":"en",Gt=tt==="de"?et:we;function Y(r){return Object.hasOwn(we,r)}function n(r,e){let t=Gt[r];return e===void 0?t:t.replace(/\{(\w+)\}/g,(a,i)=>Object.hasOwn(e,i)?String(e[i]):a)}var Xt=new Intl.DateTimeFormat(tt,{dateStyle:"medium",timeStyle:"medium"});function k(r){let e=new Date(r);return r===""||Number.isNaN(e.getTime())?r:Xt.format(e)}function _(r){return r===""?"":r.replace("T"," ").replace(/(\.\d+)?Z$/,"")+" UTC"}var Qt=document.querySelector('meta[name="airlock-token"]'),rt=Qt?.content??"";function nt(r){return Y(r.key)?n(r.key,r.params):r.key}function ee(r){let e=`stop.${r}`;return Y(e)?n(e):r}function Yt(r){if(typeof r.key=="string"&&Y(r.key)){let e=typeof r.params=="object"&&r.params!==null?r.params:void 0,t=n(r.key,e);return typeof r.detail=="string"&&r.detail!==""?n("common.error.detail",{message:t,detail:r.detail}):t}return typeof r.error=="string"&&r.error!==""?r.error:void 0}var $e=class extends Error{status;constructor(e,t){super(t),this.status=e}};function $(r){return at(r,{headers:{"X-Airlock-Token":rt,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function y(r,e){return at(r,{method:"POST",headers:{"X-Airlock-Token":rt,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function at(r,e){let t=await fetch(r,e);if(!t.ok){let a=n("common.error.status",{status:t.status});try{a=Yt(await t.json())??a}catch{}throw new $e(t.status,a)}return await t.json()}var it=()=>$("api/v1/status"),te=["read","control","configure:entity","configure:helper","configure:scene","configure:script","configure:automation"],ye=()=>$("api/v1/clients");async function re(){let r=await ye(),e=[];for(let t of r.clients??[])e.some(a=>a.id===t.id&&a.profile===t.profile)||e.push(t);return e.sort((t,a)=>t.id===a.id?t.profile.localeCompare(a.profile):t.id<a.id?-1:1),{clients:e}}var st=()=>$("api/v1/clients/waiting");function ot(r,e,t){return y("api/v1/clients/decide",{code:r,approve:e,profile:t})}function lt(r){return y("api/v1/halt",{engage:r})}var dt=()=>$("api/v1/preferences");function ct(r){return y("api/v1/preferences",{language:r})}function ht(r){return y("api/v1/clients/revoke",{grant:r})}function ut(r,e,t){let a=new URLSearchParams({client:r});return e!==""&&a.set("area",e),t!==""&&a.set("domain",t),$(`api/v1/in-force?${a.toString()}`)}function pt(r,e){let t=new URLSearchParams({entity:r,client:e});return $(`api/v1/explain?${t.toString()}`)}var gt=()=>$("api/v1/tools");function ft(r,e,t){return y("api/v1/what-if",{client:r,tool:e,arguments:t})}function mt(r){return $(r>0?`api/v1/audit?before=${r}`:"api/v1/audit")}var bt=()=>$("api/v1/changes");function ne(r){return y("api/v1/changes/undo",{id:r})}var vt=()=>$("api/v1/written"),wt=()=>$("api/v1/approvals");function $t(r,e){return y("api/v1/approvals/decide",{id:r,approve:e})}var yt=()=>$("api/v1/rules");function kt(r,e){return y("api/v1/rules/check",{base:r,rules:e})}function _t(r,e,t){return y("api/v1/rules",{base:r,rules:e,shown:t})}function At(r){return y("api/v1/rules/accept",{shown:r})}function xt(){return y("api/v1/rules/reset",{})}var Et=()=>$("api/v1/presets");var er=1e4;function tr(r){return r<60?n("common.age.seconds",{s:r}):n("common.age.minutes",{m:Math.floor(r/60),s:r%60})}function rr(r){return r.change?r.change.creation?n("approvals.verb.creates"):n(r.change.deletion?"approvals.verb.deletes":"approvals.verb.changes"):""}var ke=class extends f{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},er)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await wt();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await $t(e,t),this.message=t?n("approvals.done.approved"):n("approvals.done.denied"),this.failure=""}catch(a){this.message="",this.failure=a instanceof Error?a.message:String(a)}finally{this.busy="",await this.load()}}}render(){return s`
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.failure?s`<div class="alert" role="alert">${this.failure}</div>`:o}
      ${this.message?s`<div class="done" role="status">${this.message}</div>`:o}
      ${this.waiting?this.renderList(this.waiting):o}
    `}renderList(e){return e.length===0?s`<p>${n("approvals.empty")}</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return s`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(a=>s`<dt>${n("common.label.entity")}</dt>
              <dd>${a.id}${a.name?` — ${a.name}`:""}</dd>
              <dt>${n("approvals.label.state_now")}</dt>
              <dd>${a.known?a.state:n("approvals.state_unknown")}</dd>
              ${a.rules?.length?s`<dt>${n("approvals.label.decided_by")}</dt>
                    <dd>
                      ${a.use==="control"?`${n("approvals.use.control")}: `:""}${a.use==="read"?`${n("approvals.use.read")}: `:""}${a.rules.join(", ")}
                    </dd>`:o}`)}
        ${t?s`<dt>${rr(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:o}
        <dt>${n("approvals.label.requested_by")}</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>${n("common.label.tool")}</dt>
        <dd>${e.tool}</dd>
        <dt>${n("approvals.label.arguments")}</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>${n("common.label.waiting_since")}</dt>
        <dd>${tr(e.waiting_seconds)}</dd>
      </dl>
      ${t?s`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${n("common.column.field")}</th>
                    <th>${t.creation?"—":n("approvals.column.now")}</th>
                    <th>${t.deletion?"—":n("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(a=>this.renderRow(a))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${n(t.creation?"approvals.note.creation":t.deletion?"approvals.note.deletion":"approvals.note.update")}
              ${t.note??""}
            </p>`:o}
      <p class="note">${n("approvals.note.summary")}</p>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!0)}}>
        ${this.busy===e.id?n("common.sending"):n("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!1)}}>${n("common.deny")}</button>
    </section>`}renderRow(e){return s`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?s`<code>${e.before}</code>`:o}</td>
      <td>${e.in_after?s`<code>${e.after}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-approvals",ke);var Ct=400;function nr(r){if(r==null)return"";let e=JSON.stringify(r),t=Array.from(e);return t.length>Ct?`${t.slice(0,Ct).join("")} …`:e}var _e=class extends f{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=g`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let a=await mt(e);if(t!==this.request)return;this.page=a,this.from=e,this.error=""}catch(a){t===this.request&&(this.error=a instanceof Error?a.message:String(a))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return s`
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${e?this.renderPage(e):o}
    `}renderPage(e){return s`
      ${e.broken?s`<div class="alert" role="alert">
            <strong>${n("audit.broken.title")}</strong> ${n("audit.broken.detail",{reason:e.broken})}
          </div>`:s`<p class="ok">
            ${n("audit.intact",{count:e.verified})}
          </p>`}
      <p class="note">${n("audit.note")}</p>
      <div class="nav">
        <button ?disabled=${this.loading} @click=${()=>{this.load(0)}}>
          ${this.from===0?n("audit.button.reload"):n("audit.button.newest")}
        </button>
        <button ?disabled=${this.loading||e.older===0} @click=${()=>{this.load(e.older)}}>
          ${n("audit.button.older")}
        </button>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>${n("audit.column.time")}</th>
              <th>${n("audit.column.event")}</th>
              <th>${n("common.label.application")}</th>
              <th>${n("audit.column.tool")}</th>
              <th>${n("audit.column.decision")}</th>
              <th>${n("audit.column.result")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.records.length===0?s`<tr>
                  <td colspan="7">${this.from===0?n("audit.empty"):n("audit.empty_older")}</td>
                </tr>`:e.records.map(t=>this.renderRecord(t))}
          </tbody>
        </table>
      </div>
    `}renderRecord(e){let t=nr(e.arguments),a=e.rules??[];return s`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap" title=${_(e.time)}>${k(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?s`<br /><small>${n("common.by",{name:e.approver})}</small>`:o}</td>
      <td>${e.tool??""}${t?s`<br /><code>${t}</code>`:o}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${n("audit.omitted",{count:e.omitted})}`:""}
        ${a.length>0?s`<br /><small>${a.join(", ")}</small>`:o}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?s`<br /><small>${n("audit.duration",{ms:e.duration_ms})}</small>`:o}
      </td>
    </tr>`}};customElements.define("airlock-audit",_e);var Ae=class extends f{static properties={header:{}};constructor(){super(),this.header=""}static styles=g`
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
  `;render(){return s`${this.header?s`<h2>${this.header}</h2>`:null}
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",Ae);function ar(r){let e=r.change,t=`${e.kind}${e.object?` ${e.object}`:""}`;return e.creation?n("changes.title.created",{what:t}):n(e.deletion?"changes.title.deleted":"changes.title.changed",{what:t})}var xe=class extends f{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await bt();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await ne(e),this.message=n("changes.done"),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return s`
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.failure?s`<div class="alert" role="alert">${this.failure}</div>`:o}
      ${this.message?s`<div class="done" role="status">${this.message}</div>`:o}
      ${this.made?this.renderList(this.made):o}
    `}renderList(e){return e.length===0?s`<p>${n("changes.empty")}</p>`:s`
      <p class="note">${n("changes.note")}</p>
      ${e.map(t=>this.renderChange(t))}
    `}renderChange(e){let t=e.change;return s`<section>
      <p>
        <strong>${ar(e)}</strong>
        ${e.failed?s`<span class="warn">${n("changes.not_made",{reason:e.failed})}</span>`:e.undone?s`${n("changes.undone")} <span title=${_(e.undone.time)}>${k(e.undone.time)}</span>
                <small>${n("common.by",{name:e.undone.by})}</small>`:o}
        ${e.unconfirmed?s`<span class="warn">${n("changes.unconfirmed",{reason:e.unconfirmed})}</span>`:o}
        <br /><small
          ><span title=${_(e.time)}>${k(e.time)}</span> ·
          ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
        >
      </p>
      <details>
        <summary>${n("changes.details")}</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>${n("common.column.field")}</th>
                <th>${n("changes.column.before")}</th>
                <th>${n("changes.column.after")}</th>
              </tr>
            </thead>
            <tbody>
              ${t.rows.map(a=>this.renderRow(a))}
            </tbody>
          </table>
        </div>
      </details>
      ${e.undoable?s`<button ?disabled=${this.busy!==""} @click=${()=>{this.undo(e.id)}}>
            ${this.busy===e.id?n("changes.button.undoing"):n("changes.button.undo")}
          </button>`:o}
    </section>`}renderRow(e){return s`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?s`<code>${e.before}</code>`:o}</td>
      <td>${e.in_after?s`<code>${e.after}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-changes",xe);function ir(r){let e;return r.decision==="deny"?e=r.rules.length>0?n("written.denied",{rules:r.rules.join(", ")}):n("written.no_rule"):e=r.decision?ee(r.decision):"",r.place&&(e+=` ${n("written.at",{place:r.place})}`),e}var Ee=class extends f{static properties={items:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.items=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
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
    section.flagged {
      border-left: 4px solid var(--error-color);
      padding-left: var(--ha-space-3);
    }
    section.undecided {
      border-left: 4px solid var(--warning-color);
      padding-left: var(--ha-space-3);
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
    ul {
      margin: 0 0 var(--ha-space-2);
      padding-left: var(--ha-space-5);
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await vt();if(e!==this.request)return;this.items=t.written,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await ne(e),this.message=n("changes.done"),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return s`
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.failure?s`<div class="alert" role="alert">${this.failure}</div>`:o}
      ${this.message?s`<div class="done" role="status">${this.message}</div>`:o}
      ${this.items?this.renderList(this.items):o}
      <button ?disabled=${this.busy!==""} @click=${()=>{this.load()}}>${n("written.load")}</button>
    `}renderList(e){return e.length===0?s`<p>${n("written.empty")}</p>`:s`
      <p class="note">${n("written.note")}</p>
      ${e.map(t=>this.renderItem(t))}
    `}renderItem(e){let t=e.object||e.key||"";return s`<section class=${e.state}>
      <p>
        <strong>${n("written.title",{kind:e.kind,what:t})}</strong>
        — <span class=${e.state==="flagged"?"warn":""}>${n(`written.state.${e.state}`)}</span>
        ${e.state==="flagged"||e.state==="undecided"?s`<br />${ir(e)}`:o}
        ${e.state==="undecided"&&e.reason?s`<br /><small>${e.reason}</small>`:o}
        <br /><small
          ><span title=${_(e.time)}>${k(e.time)}</span> ·
          ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
        >
      </p>
      ${e.object?o:s`<p class="note">${n("written.object_unknown")}</p>`}
      ${e.changed_since?s`<p class="warn">${n("written.changed_since")}</p>`:o}
      ${e.state==="allowed"&&e.entities.length>0?s`<ul>
            ${e.entities.map(a=>s`<li>
                  <code>${a.id}</code>${a.name?` (${a.name})`:""} ${a.use?n(`approvals.use.${a.use}`):""}
                  ${a.rules&&a.rules.length>0?s`<small>${a.rules.join(", ")}</small>`:o}
                </li>`)}
          </ul>`:o}
      ${e.view?s`<details>
            <summary>${n("written.details")}</summary>
            <div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${n("common.column.field")}</th>
                    <th>${n("written.column.written")}</th>
                    <th>${n("written.column.now")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${e.view.rows.map(a=>this.renderRow(a))}
                </tbody>
              </table>
            </div>
          </details>`:o}
      ${e.state!=="gone"&&!e.changed_since?s`<button ?disabled=${this.busy!==""} @click=${()=>{this.undo(e.change)}}>
            ${this.busy===e.change?n("changes.button.undoing"):n("changes.button.undo")}
          </button>`:o}
    </section>`}renderRow(e){return s`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?s`<code>${e.before}</code>`:o}</td>
      <td>${e.in_after?s`<code>${e.after}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-written",Ee);var St={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},Tt=r=>(...e)=>({_$litDirective$:r,values:e}),ae=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,a){this._$Ct=e,this._$AM=t,this._$Ci=a}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:sr}=Qe,Rt=r=>r;var Pt=()=>document.createComment(""),L=(r,e,t)=>{let a=r._$AA.parentNode,i=e===void 0?r._$AB:e._$AA;if(t===void 0){let l=a.insertBefore(Pt(),i),d=a.insertBefore(Pt(),i);t=new sr(l,d,r,r.options)}else{let l=t._$AB.nextSibling,d=t._$AM,u=d!==r;if(u){let c;t._$AQ?.(r),t._$AM=r,t._$AP!==void 0&&(c=r._$AU)!==d._$AU&&t._$AP(c)}if(l!==i||u){let c=t._$AA;for(;c!==l;){let m=Rt(c).nextSibling;Rt(a).insertBefore(c,i),c=m}}}return t},S=(r,e,t=r)=>(r._$AI(e,t),r),or={},zt=(r,e=or)=>r._$AH=e,Nt=r=>r._$AH,ie=r=>{r._$AR(),r._$AA.remove()};var Dt=(r,e,t)=>{let a=new Map;for(let i=e;i<=t;i++)a.set(r[i],i);return a},Ce=Tt(class extends ae{constructor(r){if(super(r),r.type!==St.CHILD)throw Error("repeat() can only be used in text expressions")}dt(r,e,t){let a;t===void 0?t=e:e!==void 0&&(a=e);let i=[],l=[],d=0;for(let u of r)i[d]=a?a(u,d):d,l[d]=t(u,d),d++;return{values:l,keys:i}}render(r,e,t){return this.dt(r,e,t).values}update(r,[e,t,a]){let i=Nt(r),{values:l,keys:d}=this.dt(e,t,a);if(!Array.isArray(i))return this.ut=d,l;let u=this.ut??=[],c=[],m,v,h=0,b=i.length-1,p=0,w=l.length-1;for(;h<=b&&p<=w;)if(i[h]===null)h++;else if(i[b]===null)b--;else if(u[h]===d[p])c[p]=S(i[h],l[p]),h++,p++;else if(u[b]===d[w])c[w]=S(i[b],l[w]),b--,w--;else if(u[h]===d[w])c[w]=S(i[h],l[w]),L(r,c[w+1],i[h]),h++,w--;else if(u[b]===d[p])c[p]=S(i[b],l[p]),L(r,i[h],i[b]),b--,p++;else if(m===void 0&&(m=Dt(d,p,w),v=Dt(u,h,b)),m.has(u[h]))if(m.has(u[b])){let A=v.get(d[p]),le=A!==void 0?i[A]:null;if(le===null){let De=L(r,i[h]);S(De,l[p]),c[p]=De}else c[p]=S(le,l[p]),L(r,i[h],le),i[A]=null;p++}else ie(i[b]),b--;else ie(i[h]),h++;for(;p<=w;){let A=L(r,c[w+1]);S(A,l[p]),c[p++]=A}for(;h<=b;){let A=i[h++];A!==null&&ie(A)}return this.ut=d,zt(r,c),C}});var lr=1e4;function dr(r){return r<60?n("common.age.seconds",{s:r}):n("common.age.minutes",{m:Math.floor(r/60),s:r%60})}var Se=class extends f{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=g`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},lr)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,a]=await Promise.all([st(),ye()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=a.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(a){this.message="",this.failure=a instanceof Error?a.message:String(a)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let a=t?this.chosen[e]??"":"";this.press(e,async()=>(await ot(e,t,a),t?n("clients.done.approved",{profile:a}):n("clients.done.denied")))}revoke(e){this.press(e,async()=>(await ht(e),n("clients.done.revoked")))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return s`
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.failure?s`<div class="alert" role="alert">${this.failure}</div>`:o}
      ${this.message?s`<div class="done" role="status">${this.message}</div>`:o}
      ${this.waiting?this.renderWaiting(this.waiting):o}
      ${this.approved?this.renderApproved(this.approved):o}
    `}renderWaiting(e){return s`<h3>${n("clients.waiting.heading")}</h3>
      ${e.length===0?s`<p>${n("clients.waiting.empty")}</p>`:Ce(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return s`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>${n("common.label.application")}</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>${n("clients.label.identified_by")}</dt>
        <dd>${e.client_host}</dd>
        <dt>${n("clients.label.answer_to")}</dt>
        <dd>
          ${e.redirect_host}${e.loopback?s` <span class="warn">${n("clients.loopback")}</span>`:o}
        </dd>
        <dt>${n("common.label.waiting_since")}</dt>
        <dd>${dr(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">${n("clients.note.approve_only")}</p>
      <label
        >${n("common.label.profile")}
        <select @change=${a=>this.onProfile(e.code,a)}>
          <option value="" ?selected=${t===""}>${n("clients.profile.choose")}</option>
          ${this.profiles.map(a=>s`<option value=${a} ?selected=${a===t}>${a}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?n("common.sending"):n("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>${n("common.deny")}</button>
    </section>`}renderApproved(e){return s`<h3>${n("clients.approved.heading")}</h3>
      ${e.length===0?s`<p>${n("clients.approved.empty")}</p>`:Ce(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return s`<section>
      <dl>
        <dt>${n("common.label.application")}</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>${n("common.label.profile")}</dt>
        <dd>${e.profile}</dd>
        <dt>${n("clients.label.approved")}</dt>
        <dd title=${_(e.created)}>${k(e.created)}</dd>
        <dt>${n("clients.label.last_used")}</dt>
        <dd title=${_(e.last_used)}>${k(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?s`<p>${n("clients.revoke.confirm")}</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?n("common.sending"):n("clients.button.revoke")}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>${n("common.cancel")}</button>`:s`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>${n("clients.button.revoke_access")}</button>`}
    </section>`}};customElements.define("airlock-clients",Se);var se=g`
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
`;function j(r){let e=r.effect==="allow"||r.effect==="ask"||r.effect==="deny",t=r.rules??[];return s`${r.effect?s`<span class="chip ${e?r.effect:""}">${r.effect}</span>`:o}${r.no_match?s`<span class="marker">${n("cell.no_rule")}</span>`:o}${r.raised?s`<span class="marker">${n("cell.raised")}</span>`:o}
    ${r.stop?s`<span class="rules">${n("cell.stop",{stop:ee(r.stop)})}</span>`:t.length>0?s`<span class="rules">${t.join(", ")}</span>`:o}`}var Te=class extends f{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[se,g`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await re();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let a=this.clients[0];a!==void 0&&(this.client=a.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await ut(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,a=this.client;this.explain=void 0;try{let i=await pt(e,a);if(t!==this.request)return;this.explain=i,this.error=""}catch(i){t===this.request&&this.fail(i)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?s`<div class="alert" role="alert">${this.error}</div>`:o:this.clients.length===0?s`<p>${n("in_force.no_client")}</p>`:s`
      <form @submit=${this.onSubmit}>
        <label
          >${n("common.label.client")}
          <select @change=${this.onClient}>
            ${this.clients.map(e=>s`<option value=${e.id} ?selected=${e.id===this.client}>
                  ${e.name||e.id} (${e.profile})
                </option>`)}
          </select>
        </label>
        <label
          >${n("common.label.area")}
          <input name="area" .value=${this.area} placeholder=${n("in_force.placeholder.area")} autocomplete="off" />
        </label>
        <label
          >${n("in_force.label.domain")}
          <input name="domain" .value=${this.domain} placeholder=${n("in_force.placeholder.domain")} autocomplete="off" />
        </label>
        <button class="apply" type="submit">${n("in_force.button.show")}</button>
      </form>
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.loading?s`<p>${n("in_force.loading")}</p>`:o}
      ${this.inForce?this.renderInForce(this.inForce):o}
      ${this.explain?this.renderExplain(this.explain):o}
    `}renderInForce(e){let t=e.rows??[],a=this.explain?.row.entity_id;return s`
      <dl class="meta">
        <dt>${n("common.label.rules")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>${n("common.label.profile")}</dt>
        <dd>${e.client.profile}</dd>
        <dt>${n("in_force.label.list_tools")}</dt>
        <dd>${j(e.list_runs)}</dd>
      </dl>
      ${t.length===0?s`<p>${n("in_force.no_entity")}</p>`:s`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${n("common.label.entity")}</th>
                  <th>${n("common.label.area")}</th>
                  ${te.map(i=>s`<th>${i}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(i=>this.renderRow(i,i.entity_id===a))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return s`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||s`<span class="absent">—</span>`}</td>
      ${te.map(i=>{let l=e.classes[i];return s`<td>
          ${l?j(l):s`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,a=i=>(i??[]).length>0?(i??[]).join(", "):"—";return s`<section class="explain">
      <h3>${t.entity_id}</h3>
      <dl class="meta">
        <dt>${n("in_force.label.in_registry")}</dt>
        <dd>${t.in_registry?n("in_force.yes"):n("in_force.no")}</dd>
        <dt>${n("in_force.label.devices")}</dt>
        <dd>${a(t.devices)}</dd>
        <dt>${n("common.label.area")}</dt>
        <dd>${t.area||"—"}</dd>
        <dt>${n("in_force.label.floor")}</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>${n("in_force.label.labels")}</dt>
        <dd>${a(t.labels)}</dd>
        <dt>${n("in_force.label.device_class")}</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>${n("in_force.label.integration")}</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>${n("in_force.label.entity_category")}</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${te.map(i=>{let l=e.row.classes[i];if(l===void 0)return o;let d=e.matches[i]??[];return s`<h4>${i}: ${j(l)}</h4>
          ${d.length===0?s`<p class="absent">${n("in_force.no_rule")}</p>`:s`<ul>
                ${d.map(u=>s`<li><code>${u.rule}</code>: ${u.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",Te);var Re="Read everything";function U(r){return r instanceof Error?r.message:String(r)}function oe(r){let e=r.clients.client?n("rules.whom.client",{client:r.clients.client}):r.clients.profile?n("rules.whom.profile",{profile:r.clients.profile}):n("rules.whom.every"),t=n("rules.summary",{name:r.name,id:r.id,effect:r.effect,classes:r.classes.join(", "),whom:e});return r.enabled?t:n("rules.summary.off",{summary:t})}var Pe=class extends f{static properties={set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1}static styles=g`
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
  `;connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets()}async load(e){try{let t=await yt();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=U(t)}}async loadPresets(){try{this.presets=(await Et()).presets}catch(e){this.error=U(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await kt(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=U(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply";return}this.busy=!0,this.confirm="";try{let t=await _t(this.set.hash,this.checkedText,e.shown);this.message=n("rules.done.applied",{count:t.count}),this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=U(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||!this.set)){if(this.confirm!==e){this.confirm=e;return}this.busy=!0,this.confirm="";try{e==="accept"?(await At(this.set.hash),this.message=n("rules.done.accepted")):(await xt(),this.message=n("rules.done.reset",{name:Re})),this.failure="",this.changed()}catch(t){this.failure=U(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure=n("rules.preset.not_json");return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure=n("rules.preset.no_list");return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=n("rules.preset.added",{name:e.name})}render(){return s`
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.failure?s`<div class="alert" role="alert">${this.failure}</div>`:o}
      ${this.message?s`<div class="done" role="status">${this.message}</div>`:o}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):o}
    `}renderBroken(e){return s`
      <div class="alert" role="alert"><strong>${n("rules.broken.title")}</strong> ${e.broken}</div>
      ${e.acceptable?s`<p>${n("rules.broken.acceptable")}</p>
            <pre>${e.text}</pre>
            <button ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?n("rules.button.accept_confirm"):n("rules.button.accept")}
            </button>`:e.text?s`<p>${n("rules.broken.unusable")}</p>
              <pre>${e.text}</pre>`:o}
      <button class="stop" ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?n("rules.button.reset_confirm",{name:Re}):n("rules.button.reset",{name:Re})}
      </button>
      ${this.confirm?s`<button @click=${()=>this.confirm=""}>${n("common.cancel")}</button>`:o}
    `}renderEditor(e){let t=this.draft!==e.text;return s`
      <p>${n("rules.in_force",{count:e.count})}</p>
      <label for="draft" class="note">${n("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>
      <div>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>${n("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens?"stop":""}
          ?disabled=${this.busy||!this.applicable()}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?n("rules.button.apply_confirm"):n("rules.button.apply")}
        </button>
        ${this.confirm?s`<button @click=${()=>this.confirm=""}>${n("common.cancel")}</button>`:o}
        <button ?disabled=${this.busy} @click=${()=>{this.load(!0)}}>
          ${t?n("rules.button.discard"):n("rules.button.reread")}
        </button>
      </div>
      <p class="note">
        ${n("rules.note.apply")}
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):o} ${this.renderPresets()}
    `}renderChecked(e){if(!e.valid)return s`<div class="alert" role="alert">${n("rules.invalid",{error:e.error??""})}</div>`;let t=e.rules,a=t.added.length+t.removed.length+t.changed.length===0;return s`
      <h3>${n("rules.checked.heading")}</h3>
      ${this.checkedText!==this.draft?s`<div class="alert" role="alert">${n("rules.checked.edited")}</div>`:o}
      ${e.stale?s`<div class="alert" role="alert">
            ${n("rules.checked.stale")}
          </div>`:o}
      ${e.loosens?s`<p class="loosens">${n("rules.checked.loosens")}</p>`:o}
      ${a?s`<p>${n("rules.checked.none")}</p>`:o}
      ${t.added.length?s`<p>${n("rules.checked.added")}</p>
            <ul>
              ${t.added.map(i=>this.renderLine(oe(i.rule),i.loosens))}
            </ul>`:o}
      ${t.removed.length?s`<p>${n("rules.checked.removed")}</p>
            <ul>
              ${t.removed.map(i=>this.renderLine(oe(i.rule),i.loosens))}
            </ul>`:o}
      ${t.changed.length?s`<p>${n("rules.checked.changed")}</p>
            <ul>
              ${t.changed.map(i=>this.renderLine(`${oe(i.before)} → ${oe(i.after)}`,i.loosens))}
            </ul>`:o}
      ${this.renderEffects(e)}
    `}renderLine(e,t){return s`<li>${e}${t?s` <span class="loosens">${n("rules.checked.line_loosens")}</span>`:o}</li>`}renderEffects(e){return e.unread?s`<p class="note">${n("rules.effects.unread",{reason:e.unread})}</p>`:e.effects.length===0?s`<p class="note">${n("rules.effects.none")}</p>`:s`<p>${n("rules.effects.some")}</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>${n("common.label.application")}</th>
              <th>${n("rules.effects.column.class")}</th>
              <th>${n("rules.effects.column.from")}</th>
              <th>${n("rules.effects.column.to")}</th>
              <th>${n("rules.effects.column.entities")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.effects.map(t=>this.renderEffect(t))}
          </tbody>
        </table>
      </div>
      <p class="note">${n("rules.effects.note")}</p>`}renderEffect(e){let t=e.count-e.examples.length;return s`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${e.class}</td>
      <td>${e.from}</td>
      <td class=${e.loosens?"loosens":""}>${e.to}</td>
      <td>
        ${t>0?n("rules.effects.more",{count:e.count,examples:e.examples.join(", "),more:t}):`${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`}renderPresets(){return this.presets.length===0?o:s`<h3>${n("rules.presets.heading")}</h3>
      <p class="note">${n("rules.presets.note")}</p>
      ${this.presets.map(e=>s`<p>
            <strong>${e.name}</strong>: ${e.description}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>${n("rules.presets.add")}</button>
          </p>`)}`}};customElements.define("airlock-rules",Pe);var Lt={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function cr(r){let e={};if(typeof r=="object"&&r!==null){let t=r,a=Array.isArray(t.required)?t.required.filter(i=>typeof i=="string"):[];for(let i of a){let l=t.properties?.[i]?.type;e[i]=typeof l=="string"&&l in Lt?Lt[l]:null}}return JSON.stringify(e,null,2)}var ze=class extends f{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[se,g`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,a]=await Promise.all([re(),gt()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=a.tools??[],this.client=this.clients[0]?.id??"";let i=this.tools[0];i!==void 0&&this.selectTool(i),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=cr(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,a=this.tools?.find(i=>i.name===t);a!==void 0&&this.selectTool(a)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let a;try{a=JSON.parse(this.args)}catch{this.error=n("what_if.not_json");return}this.loading=!0;try{let i=await ft(this.client,this.tool,a);if(t!==this.request)return;this.answer=i,this.error=""}catch(i){t===this.request&&this.fail(i)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?s`<div class="alert" role="alert">${this.error}</div>`:o:this.clients.length===0?s`<p>${n("what_if.no_client")}</p>`:s`
      <p>${n("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${n("common.label.client")}
            <select @change=${this.onClient}>
              ${this.clients.map(e=>s`<option value=${e.id} ?selected=${e.id===this.client}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >${n("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(e=>s`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >${n("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">${n("what_if.button.foresee")}</button>
      </form>
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:o}
      ${this.loading?s`<p>${n("what_if.asking")}</p>`:o} ${this.answer?this.renderAnswer(this.answer):o}
    `}renderAnswer(e){let t;return e.refusal?t=n("what_if.outcome.refused"):e.filtered?t=n("what_if.outcome.filtered"):e.needs_approval?t=n("what_if.outcome.approval"):t=n("what_if.outcome.runs"),s`<dl>
      ${e.halted?s`<dt>${n("what_if.label.kill_switch")}</dt>
            <dd class="halted">${n("what_if.halted")}</dd>`:o}
      <dt>${n("what_if.label.decision")}</dt>
      <dd>${j(e)}</dd>
      <dt>${n("what_if.label.outcome")}</dt>
      <dd>${t}</dd>
      ${e.refusal?s`<dt>${n("what_if.label.record")}</dt>
            <dd><code>${e.refusal}</code></dd>`:o}
      ${e.object?s`<dt>${n("what_if.label.changes")}</dt>
            <dd><code>${e.object}</code></dd>`:o}
      <dt>${n("common.label.tool")}</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>${n("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${n("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",ze);var jt=g`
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
`,Ht=g`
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
`;var Ne=class extends f{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0},language:{state:!0},languageFailure:{state:!0}};constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1,this.language=void 0,this.languageFailure=""}static styles=[jt,g`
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
    `];connectedCallback(){super.connectedCallback(),this.load(),this.loadLanguage()}async loadLanguage(){try{this.language=(await dt()).language,this.languageFailure=""}catch(e){this.languageFailure=e instanceof Error?e.message:String(e)}}async setLanguage(e){try{await ct(e.value),location.reload()}catch(t){e.value=this.language??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async load(){try{this.status=await it(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await lt(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}render(){return s`<main @airlock-rules-changed=${()=>{this.load()}}>
      ${this.error?s`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card .header=${n("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${n("app.card.clients")}><airlock-clients></airlock-clients></airlock-card>
      <airlock-card .header=${n("app.card.rules")}><airlock-rules></airlock-rules></airlock-card>
      <airlock-card .header=${n("app.card.in_force")}><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card .header=${n("app.card.what_if")}><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card .header=${n("app.card.written")}><airlock-written></airlock-written></airlock-card>
      <airlock-card .header=${n("app.card.changes")}><airlock-changes></airlock-changes></airlock-card>
      <airlock-card .header=${n("app.card.audit")}><airlock-audit></airlock-audit></airlock-card>
    </main>`}renderStatus(e){return s`<airlock-card header="ha-airlock">
      ${e.notices.map(t=>s`<div class="alert" role="alert">${nt(t)}</div>`)}
      <dl>
        <dt>${n("app.label.state")}</dt>
        <dd>
          ${e.halted?s`<span class="halted">${n("app.state.halted")}</span>`:s`<span class="running">${n("app.state.running")}</span>`}
          <div>${this.renderSwitch(e.halted)}</div>
          ${this.failure?s`<div class="alert" role="alert">${this.failure}</div>`:null}
        </dd>
        <dt>${n("app.label.version")}</dt>
        <dd>${e.version}</dd>
        <dt>${n("common.label.rules")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?s`<dt>${n("app.label.rules_broken")}</dt>
              <dd class="halted">${e.rules_broken}</dd>`:null}
        <dt>${n("app.label.page")}</dt>
        <dd><code>${e.bundle_hash}</code></dd>
        <dt>${n("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
      </dl>
    </airlock-card>`}renderLanguage(){let e=[["",n("app.language.browser")],["en",n("app.language.en")],["de",n("app.language.de")]];return s`<select
        aria-label=${n("app.label.language")}
        ?disabled=${this.language===void 0}
        @change=${t=>{this.setLanguage(t.target)}}
      >
        ${e.map(([t,a])=>s`<option value=${t} ?selected=${this.language===t}>${a}</option>`)}
      </select>
      ${this.languageFailure?s`<div class="alert" role="alert">${this.languageFailure}</div>`:null}`}renderSwitch(e){return e?s`<button ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?n("app.button.release_confirm"):n("app.button.release")}
      </button>
      ${this.confirm?s`<button @click=${()=>this.confirm=!1}>${n("common.cancel")}</button>`:null}`:s`<button class="stop" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        ${n("app.button.halt")}
      </button>`}};customElements.define("airlock-app",Ne);var Mt=Ht.styleSheet;Mt&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Mt]);document.body.append(document.createElement("airlock-app"));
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
