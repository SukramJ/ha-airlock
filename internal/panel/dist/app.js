var xe=globalThis,Ae=xe.ShadowRoot&&(xe.ShadyCSS===void 0||xe.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,tt=Symbol(),Vt=new WeakMap,ae=class{constructor(e,t,s){if(this._$cssResult$=!0,s!==tt)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Ae&&e===void 0){let s=t!==void 0&&t.length===1;s&&(e=Vt.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),s&&Vt.set(t,e))}return e}toString(){return this.cssText}},Jt=n=>new ae(typeof n=="string"?n:n+"",void 0,tt),f=(n,...e)=>{let t=n.length===1?n[0]:e.reduce((s,a,l)=>s+(d=>{if(d._$cssResult$===!0)return d.cssText;if(typeof d=="number")return d;throw Error("Value passed to 'css' function must be a 'css' function result: "+d+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(a)+n[l+1],n[0]);return new ae(t,n,tt)},Kt=(n,e)=>{if(Ae)n.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let s=document.createElement("style"),a=xe.litNonce;a!==void 0&&s.setAttribute("nonce",a),s.textContent=t.cssText,n.appendChild(s)}},nt=Ae?n=>n:n=>n instanceof CSSStyleSheet?(e=>{let t="";for(let s of e.cssRules)t+=s.cssText;return Jt(t)})(n):n;var{is:Pr,defineProperty:zr,getOwnPropertyDescriptor:Nr,getOwnPropertyNames:Dr,getOwnPropertySymbols:Hr,getPrototypeOf:jr}=Object,Se=globalThis,Zt=Se.trustedTypes,Or=Zt?Zt.emptyScript:"",qr=Se.reactiveElementPolyfillSupport,oe=(n,e)=>n,rt={toAttribute(n,e){switch(e){case Boolean:n=n?Or:null;break;case Object:case Array:n=n==null?n:JSON.stringify(n)}return n},fromAttribute(n,e){let t=n;switch(e){case Boolean:t=n!==null;break;case Number:t=n===null?null:Number(n);break;case Object:case Array:try{t=JSON.parse(n)}catch{t=null}}return t}},Qt=(n,e)=>!Pr(n,e),Gt={attribute:!0,type:String,converter:rt,reflect:!1,useDefault:!1,hasChanged:Qt};Symbol.metadata??=Symbol("metadata"),Se.litPropertyMetadata??=new WeakMap;var D=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Gt){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let s=Symbol(),a=this.getPropertyDescriptor(e,s,t);a!==void 0&&zr(this.prototype,e,a)}}static getPropertyDescriptor(e,t,s){let{get:a,set:l}=Nr(this.prototype,e)??{get(){return this[t]},set(d){this[t]=d}};return{get:a,set(d){let c=a?.call(this);l?.call(this,d),this.requestUpdate(e,c,s)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Gt}static _$Ei(){if(this.hasOwnProperty(oe("elementProperties")))return;let e=jr(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(oe("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(oe("properties"))){let t=this.properties,s=[...Dr(t),...Hr(t)];for(let a of s)this.createProperty(a,t[a])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[s,a]of t)this.elementProperties.set(s,a)}this._$Eh=new Map;for(let[t,s]of this.elementProperties){let a=this._$Eu(t,s);a!==void 0&&this._$Eh.set(a,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let s=new Set(e.flat(1/0).reverse());for(let a of s)t.unshift(nt(a))}else e!==void 0&&t.push(nt(e));return t}static _$Eu(e,t){let s=t.attribute;return s===!1?void 0:typeof s=="string"?s:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let s of t.keys())this.hasOwnProperty(s)&&(e.set(s,this[s]),delete this[s]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Kt(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,s){this._$AK(e,s)}_$ET(e,t){let s=this.constructor.elementProperties.get(e),a=this.constructor._$Eu(e,s);if(a!==void 0&&s.reflect===!0){let l=(s.converter?.toAttribute!==void 0?s.converter:rt).toAttribute(t,s.type);this._$Em=e,l==null?this.removeAttribute(a):this.setAttribute(a,l),this._$Em=null}}_$AK(e,t){let s=this.constructor,a=s._$Eh.get(e);if(a!==void 0&&this._$Em!==a){let l=s.getPropertyOptions(a),d=typeof l.converter=="function"?{fromAttribute:l.converter}:l.converter?.fromAttribute!==void 0?l.converter:rt;this._$Em=a;let c=d.fromAttribute(t,l.type);this[a]=c??this._$Ej?.get(a)??c,this._$Em=null}}requestUpdate(e,t,s,a=!1,l){if(e!==void 0){let d=this.constructor;if(a===!1&&(l=this[e]),s??=d.getPropertyOptions(e),!((s.hasChanged??Qt)(l,t)||s.useDefault&&s.reflect&&l===this._$Ej?.get(e)&&!this.hasAttribute(d._$Eu(e,s))))return;this.C(e,t,s)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:s,reflect:a,wrapped:l},d){s&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,d??t??this[e]),l!==!0||d!==void 0)||(this._$AL.has(e)||(this.hasUpdated||s||(t=void 0),this._$AL.set(e,t)),a===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[a,l]of this._$Ep)this[a]=l;this._$Ep=void 0}let s=this.constructor.elementProperties;if(s.size>0)for(let[a,l]of s){let{wrapped:d}=l,c=this[a];d!==!0||this._$AL.has(a)||c===void 0||this.C(a,void 0,l,c)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(s=>s.hostUpdate?.()),this.update(t)):this._$EM()}catch(s){throw e=!1,this._$EM(),s}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};D.elementStyles=[],D.shadowRootOptions={mode:"open"},D[oe("elementProperties")]=new Map,D[oe("finalized")]=new Map,qr?.({ReactiveElement:D}),(Se.reactiveElementVersions??=[]).push("2.1.2");var it=globalThis,Yt=n=>n,Ee=it.trustedTypes,Xt=Ee?Ee.createPolicy("lit-html",{createHTML:n=>n}):void 0,at="$lit$",H=`lit$${Math.random().toFixed(9).slice(2)}$`,ot="?"+H,Mr=`<${ot}>`,U=document,de=()=>U.createComment(""),ce=n=>n===null||typeof n!="object"&&typeof n!="function",lt=Array.isArray,an=n=>lt(n)||typeof n?.[Symbol.iterator]=="function",st=`[ 	
\f\r]`,le=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,en=/-->/g,tn=/>/g,W=RegExp(`>|${st}(?:([^\\s"'>=/]+)(${st}*=${st}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),nn=/'/g,rn=/"/g,on=/^(?:script|style|textarea|title)$/i,dt=n=>(e,...t)=>({_$litType$:n,strings:e,values:t}),i=dt(1),ys=dt(2),$s=dt(3),T=Symbol.for("lit-noChange"),o=Symbol.for("lit-nothing"),sn=new WeakMap,I=U.createTreeWalker(U,129);function ln(n,e){if(!lt(n)||!n.hasOwnProperty("raw"))throw Error("invalid template strings array");return Xt!==void 0?Xt.createHTML(e):e}var dn=(n,e)=>{let t=n.length-1,s=[],a,l=e===2?"<svg>":e===3?"<math>":"",d=le;for(let c=0;c<t;c++){let h=n[c],b,u,p=-1,m=0;for(;m<h.length&&(d.lastIndex=m,u=d.exec(h),u!==null);)m=d.lastIndex,d===le?u[1]==="!--"?d=en:u[1]!==void 0?d=tn:u[2]!==void 0?(on.test(u[2])&&(a=RegExp("</"+u[2],"g")),d=W):u[3]!==void 0&&(d=W):d===W?u[0]===">"?(d=a??le,p=-1):u[1]===void 0?p=-2:(p=d.lastIndex-u[2].length,b=u[1],d=u[3]===void 0?W:u[3]==='"'?rn:nn):d===rn||d===nn?d=W:d===en||d===tn?d=le:(d=W,a=void 0);let w=d===W&&n[c+1].startsWith("/>")?" ":"";l+=d===le?h+Mr:p>=0?(s.push(b),h.slice(0,p)+at+h.slice(p)+H+w):h+H+(p===-2?c:w)}return[ln(n,l+(n[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),s]},ue=class n{constructor({strings:e,_$litType$:t},s){let a;this.parts=[];let l=0,d=0,c=e.length-1,h=this.parts,[b,u]=dn(e,t);if(this.el=n.createElement(b,s),I.currentNode=this.el.content,t===2||t===3){let p=this.el.content.firstChild;p.replaceWith(...p.childNodes)}for(;(a=I.nextNode())!==null&&h.length<c;){if(a.nodeType===1){if(a.hasAttributes())for(let p of a.getAttributeNames())if(p.endsWith(at)){let m=u[d++],w=a.getAttribute(p).split(H),_=/([.?@])?(.*)/.exec(m);h.push({type:1,index:l,name:_[2],strings:w,ctor:_[1]==="."?Te:_[1]==="?"?Ce:_[1]==="@"?Le:V}),a.removeAttribute(p)}else p.startsWith(H)&&(h.push({type:6,index:l}),a.removeAttribute(p));if(on.test(a.tagName)){let p=a.textContent.split(H),m=p.length-1;if(m>0){a.textContent=Ee?Ee.emptyScript:"";for(let w=0;w<m;w++)a.append(p[w],de()),I.nextNode(),h.push({type:2,index:++l});a.append(p[m],de())}}}else if(a.nodeType===8)if(a.data===ot)h.push({type:2,index:l});else{let p=-1;for(;(p=a.data.indexOf(H,p+1))!==-1;)h.push({type:7,index:l}),p+=H.length-1}l++}}static createElement(e,t){let s=U.createElement("template");return s.innerHTML=e,s}};function B(n,e,t=n,s){if(e===T)return e;let a=s!==void 0?t._$Co?.[s]:t._$Cl,l=ce(e)?void 0:e._$litDirective$;return a?.constructor!==l&&(a?._$AO?.(!1),l===void 0?a=void 0:(a=new l(n),a._$AT(n,t,s)),s!==void 0?(t._$Co??=[])[s]=a:t._$Cl=a),a!==void 0&&(e=B(n,a._$AS(n,e.values),a,s)),e}var Re=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:s}=this._$AD,a=(e?.creationScope??U).importNode(t,!0);I.currentNode=a;let l=I.nextNode(),d=0,c=0,h=s[0];for(;h!==void 0;){if(d===h.index){let b;h.type===2?b=new Q(l,l.nextSibling,this,e):h.type===1?b=new h.ctor(l,h.name,h.strings,this,e):h.type===6&&(b=new Pe(l,this,e)),this._$AV.push(b),h=s[++c]}d!==h?.index&&(l=I.nextNode(),d++)}return I.currentNode=U,a}p(e){let t=0;for(let s of this._$AV)s!==void 0&&(s.strings!==void 0?(s._$AI(e,s,t),t+=s.strings.length-2):s._$AI(e[t])),t++}},Q=class n{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,s,a){this.type=2,this._$AH=o,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=s,this.options=a,this._$Cv=a?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=B(this,e,t),ce(e)?e===o||e==null||e===""?(this._$AH!==o&&this._$AR(),this._$AH=o):e!==this._$AH&&e!==T&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):an(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==o&&ce(this._$AH)?this._$AA.nextSibling.data=e:this.T(U.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:s}=e,a=typeof s=="number"?this._$AC(e):(s.el===void 0&&(s.el=ue.createElement(ln(s.h,s.h[0]),this.options)),s);if(this._$AH?._$AD===a)this._$AH.p(t);else{let l=new Re(a,this),d=l.u(this.options);l.p(t),this.T(d),this._$AH=l}}_$AC(e){let t=sn.get(e.strings);return t===void 0&&sn.set(e.strings,t=new ue(e)),t}k(e){lt(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,s,a=0;for(let l of e)a===t.length?t.push(s=new n(this.O(de()),this.O(de()),this,this.options)):s=t[a],s._$AI(l),a++;a<t.length&&(this._$AR(s&&s._$AB.nextSibling,a),t.length=a)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let s=Yt(e).nextSibling;Yt(e).remove(),e=s}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},V=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,s,a,l){this.type=1,this._$AH=o,this._$AN=void 0,this.element=e,this.name=t,this._$AM=a,this.options=l,s.length>2||s[0]!==""||s[1]!==""?(this._$AH=Array(s.length-1).fill(new String),this.strings=s):this._$AH=o}_$AI(e,t=this,s,a){let l=this.strings,d=!1;if(l===void 0)e=B(this,e,t,0),d=!ce(e)||e!==this._$AH&&e!==T,d&&(this._$AH=e);else{let c=e,h,b;for(e=l[0],h=0;h<l.length-1;h++)b=B(this,c[s+h],t,h),b===T&&(b=this._$AH[h]),d||=!ce(b)||b!==this._$AH[h],b===o?e=o:e!==o&&(e+=(b??"")+l[h+1]),this._$AH[h]=b}d&&!a&&this.j(e)}j(e){e===o?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Te=class extends V{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===o?void 0:e}},Ce=class extends V{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==o)}},Le=class extends V{constructor(e,t,s,a,l){super(e,t,s,a,l),this.type=5}_$AI(e,t=this){if((e=B(this,e,t,0)??o)===T)return;let s=this._$AH,a=e===o&&s!==o||e.capture!==s.capture||e.once!==s.once||e.passive!==s.passive,l=e!==o&&(s===o||a);a&&this.element.removeEventListener(this.name,this,s),l&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Pe=class{constructor(e,t,s){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=s}get _$AU(){return this._$AM._$AU}_$AI(e){B(this,e)}},cn={M:at,P:H,A:ot,C:1,L:dn,R:Re,D:an,V:B,I:Q,H:V,N:Ce,U:Le,B:Te,F:Pe},Fr=it.litHtmlPolyfillSupport;Fr?.(ue,Q),(it.litHtmlVersions??=[]).push("3.3.3");var un=(n,e,t)=>{let s=t?.renderBefore??e,a=s._$litPart$;if(a===void 0){let l=t?.renderBefore??null;s._$litPart$=a=new Q(e.insertBefore(de(),l),l,void 0,t??{})}return a._$AI(n),a};var ct=globalThis,v=class extends D{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=un(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return T}};v._$litElement$=!0,v.finalized=!0,ct.litElementHydrateSupport?.({LitElement:v});var Wr=ct.litElementPolyfillSupport;Wr?.({LitElement:v});(ct.litElementVersions??=[]).push("4.2.2");var hn={"common.cancel":"Abbrechen","common.sending":"Wird gesendet …","common.approve":"Freigeben","common.deny":"Ablehnen","common.by":"von {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Feld","common.label.application":"Anwendung","common.label.tool":"Tool","common.label.profile":"Profil","common.label.rules":"Regeln","common.label.area":"Bereich","common.label.entity":"Entität","common.label.app":"App","common.label.waiting_since":"Wartet seit","common.error.status":"Der Server antwortete mit {status}.","app.card.approvals":"Wartet auf Freigabe","app.card.clients":"Anwendungen","app.card.rules":"Regeln","app.card.in_force":"Was eine Anwendung darf","app.card.what_if":"Aufruf testen","app.card.written":"In Home Assistant geschrieben","app.card.changes":"Konfigurationsänderungen","app.card.audit":"Audit-Protokoll","app.label.state":"Zustand","app.label.version":"Version","app.label.rules_broken":"Regeln defekt","app.label.rules_checksum":"Prüfsumme der Regeln","app.label.page":"Prüfsumme der Seite","app.label.confinement":"AppArmor","app.confinement.unknown":"unbekannt","app.label.language":"Sprache","app.language.browser":"Wie der Browser","app.language.en":"English","app.language.de":"Deutsch","app.label.appearance":"Darstellung","app.appearance.browser":"Wie der Browser","app.appearance.light":"Hell","app.appearance.dark":"Dunkel","app.state.halted":"Angehalten: Jeder Tool-Aufruf wird abgelehnt","app.state.running":"Läuft","app.button.halt":"Alle Tool-Aufrufe anhalten","app.button.release":"Fortsetzen","app.button.release_confirm":"Zum Fortsetzen erneut drücken: Tools laufen wieder","app.notice.flagged.one":"{count} Objekt, das ha-airlock geschrieben hat, ist nach den geltenden Regeln nicht mehr erlaubt. Es läuft weiter, bis du es rückgängig machst oder änderst.","app.notice.flagged.other":"{count} Objekte, die ha-airlock geschrieben hat, sind nach den geltenden Regeln nicht mehr erlaubt. Sie laufen weiter, bis du sie rückgängig machst oder änderst.","app.notice.flagged_link":"Anzeigen","nav.label":"Bereiche von ha-airlock","nav.overview":"Übersicht","nav.approvals":"Freigaben","nav.activity":"Aktivität","nav.rules":"Regeln","nav.access":"Zugriff","nav.applications":"Anwendungen","nav.settings":"Einstellungen","nav.badge.draft":"nicht angewendet","overview.waiting.one":"Aufruf wartet auf deine Freigabe","overview.waiting.other":"Aufrufe warten auf deine Freigabe","overview.flagged.one":"von {total} geschriebenen Objekten ist nicht mehr erlaubt","overview.flagged.other":"von {total} geschriebenen Objekten sind nicht mehr erlaubt","overview.calls.one":"Tool-Aufruf aufgezeichnet","overview.calls.other":"Tool-Aufrufe aufgezeichnet","overview.denied.one":"Tool-Aufruf von den Regeln abgelehnt","overview.denied.other":"Tool-Aufrufe von den Regeln abgelehnt","overview.rules.one":"Regel in Kraft","overview.rules.other":"Regeln in Kraft","overview.latest":"Neueste Einträge","overview.to_activity":"Alle Aktivitäten","list.search":"Suchen","list.loading":"Wird geladen …","list.value.none":"(keine)","list.facet.none":"Keine Werte.","list.facet.rule":"Regel","list.facet.kind":"Art","list.facet.state":"Zustand","list.filter.remove":"Diesen Filter entfernen","list.filter.clear":"Alle Filter löschen","list.saved.label":"Gespeichert:","list.saved.delete":"Gespeicherten Filter {name} löschen","list.saved.name":"Name des Filters","list.saved.store":"Speichern","list.saved.save":"Diesen Filter speichern","list.empty_filtered":"Nichts passt zum Filter.","list.empty_older":"Nichts Älteres.","list.count":"{from}–{to} von {total}","list.newer":"Neuere","list.older":"Ältere","list.page_size":"Einträge pro Seite","list.per_page":"{count} pro Seite","list.change_state.made":"ausgeführt","list.change_state.failed":"nicht ausgeführt","list.change_state.undone":"rückgängig gemacht","list.change_state.forgotten":"vergessen","list.change_state.unconfirmed":"nicht bestätigt","list.change_state.restored":"gelöschter Eintrag zurückgegeben","audit.label.arguments":"Argumente","audit.label.duration":"Dauer","audit.label.diff":"Änderung","audit.label.files":"Konfigurationsdateien","audit.file.read":"gelesen {path}: {bytes} Bytes, {redactions} Werte geschwärzt","audit.file.list":"aufgelistet {path}: {shown} gezeigt, {hidden} vom Boden verborgen","audit.file.root":"der Konfigurationsordner","audit.label.rules_hash":"Prüfsumme der Regeln","audit.label.hash":"Prüfsumme des Eintrags","in_force.facet.effect":"Wirkung","in_force.label.class":"Zugriffsart","in_force.label.group":"Gruppieren nach","in_force.group.area":"Bereich","in_force.group.domain":"Domäne","in_force.group.none":"nicht gruppieren","in_force.group.no_area":"Ohne Bereich","cell.no_rule":"keine Regel","cell.raised":"verschärft","cell.by_content":"und beim Aufruf nach dem, was es tut","cell.stop":"Stopp: {stop}","audit.broken.title":"Das Audit-Protokoll ist nicht intakt.","audit.broken.detail":"{reason}. Die Einträge unten sind die vor dem Bruch.","audit.intact.one":"Das Protokoll ist vollständig und unverändert ({count} Eintrag geprüft).","audit.intact.other":"Das Protokoll ist vollständig und unverändert ({count} Einträge geprüft).","audit.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. Argumente werden wie aufgezeichnet angezeigt, nach der Schwärzung, und hier gekürzt; die Datei enthält sie vollständig.","audit.intact_part.one":"Der für diese Seite gelesene Eintrag ist unverändert ({count} Eintrag geprüft, {first} bis {last}).","audit.intact_part.other":"Die für diese Seite gelesenen Einträge sind vollständig und unverändert ({count} Einträge geprüft, {first} bis {last}).","audit.count":"{shown} angezeigt, {total} passen in den Einträgen {first} bis {last}","audit.segments.one":"Das Audit-Log liegt in {count} Datei","audit.segments.other":"Das Audit-Log liegt in {count} Dateien","audit.segments.note":"Eine gewachsene Datei wird geschlossen, und das Audit-Log geht in der nächsten weiter. Was noch gilt, etwa die Regeln, ein Anhalten und beendete Freigaben, wird übernommen, sodass sich nichts ändert, wenn eine alte Datei fehlt. Alle geschlossenen Dateien werden nach jedem Start einmal geprüft.","audit.segments.wrong":"Eine Datei des Audit-Logs ist nicht intakt oder fehlt.","audit.segments.records":"Einträge {first} bis {last}","audit.segments.from":"Einträge ab {first}","audit.segments.size":"{size} MiB","audit.segments.active":"in Gebrauch, geprüft","audit.segments.unchecked":"seit dem Start noch nicht geprüft","audit.segments.verified":"geprüft, unverändert","audit.segments.broken":"nicht intakt","audit.segments.missing":"fehlt, und kein Eintrag sagt, wer sie entfernt hat","audit.segments.removed":"entfernt von {by}, siehe Eintrag {record}","audit.segments.gone_before":"Einträge {first} bis {last} fehlten schon vorher","audit.remove.button":"Bis hierher entfernen","audit.remove.confirm":"Alle Dateien bis Eintrag {last} werden mit allen Einträgen darin endgültig gelöscht. Was noch gilt, bleibt, und die Entfernung wird mit deiner Benutzerkennung aufgezeichnet. Kopiere die Dateien vorher, falls du sie noch brauchst: Sie lassen sich auch einzeln prüfen.","audit.remove.button_confirm":"Diese Dateien löschen","audit.remove.done":"Die Dateien bis Eintrag {last} wurden entfernt.","audit.label.carried":"Übernommen","audit.column.event":"Ereignis","audit.column.result":"Ergebnis","audit.filter.writes_once":"Jeder Schreibvorgang einmal","audit.empty":"Noch nichts aufgezeichnet.","audit.omitted":"{count} ausgelassen","audit.omitted_by.rules":"{count} nach den Regeln","audit.omitted_by.removed":"{count} inzwischen entfernt","audit.omitted_by.secret_state":"{count} Passwort","audit.omitted_by.presence":"{count} wo jemand ist","audit.omitted_by.unregistered":"{count} nicht registriert","audit.omitted_by.no_entity":"{count} ohne Entität","audit.omitted_by.cut":"{count} von vor der heutigen Entität","audit.omitted_by.own_app":"{count} eigene App","audit.duration":"{ms} ms","audit.label.decision":"Entscheidung","audit.label.tool":"Tool","audit.label.outcome":"Ausgang","audit.label.announced":"Angekündigt als","audit.label.announced_arguments":"Angekündigte Argumente","audit.pair.record":"Eintrag {seq}","audit.pair.record_event":"Eintrag {seq}: {event}","audit.pair.none":"Noch keiner aufgezeichnet.","audit.mark.announced":"Ausgang in Eintrag {seq}","audit.mark.open":"noch kein Ausgang","audit.mark.unknown":"Ausgang unbekannt","audit.mark.outcome":"angekündigt als Eintrag {seq}","audit.unknown.title":"Der Ausgang eines Schreibvorgangs ist unbekannt.","audit.unknown.one":"{count} Schreibvorgang wurde angekündigt, sein Ausgang ist unbekannt: Home Assistant hat nicht geantwortet, oder der Server hat angehalten, bevor er ihn festhalten konnte. Prüfe in Home Assistant, ob er ausgeführt wurde.","audit.unknown.other":"{count} Schreibvorgänge wurden angekündigt, ihr Ausgang ist unbekannt: Home Assistant hat nicht geantwortet, oder der Server hat angehalten, bevor er sie festhalten konnte. Prüfe in Home Assistant, ob sie ausgeführt wurden.","audit.unknown.link":"Diese Einträge zeigen","audit.open.one":"{count} Schreibvorgang ist angekündigt und hat noch keinen Ausgang: Eintrag {records}.","audit.open.other":"{count} Schreibvorgänge sind angekündigt und haben noch keinen Ausgang: Einträge {records}.","changes.done":"Rückgängig gemacht. Das Objekt ist wieder so wie vor der Änderung.","changes.done_differs":"Rückgängig gemacht. Home Assistant hat nicht zurückgegeben: {fields}.","changes.kept.title":"Von Home Assistant behalten, beim Rückgängigmachen zurückgegeben","changes.kept.unrecorded":"Was Home Assistant neben diesem Objekt behalten hat, etwa Labels und Bereich, wurde bei dieser Löschung nicht festgehalten. Prüfe es nach dem Rückgängigmachen.","changes.kept.column.value":"Wert","changes.referrers.title":"Verweist darauf (wird nicht geändert)","changes.referrers.none":"Nichts verweist darauf.","changes.empty":"Über ha-airlock wurde keine Konfiguration geändert.","changes.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. „Nachher“ ist das, was Home Assistant nach der Änderung enthielt, von ha-airlock zurückgelesen. Rückgängig machen schreibt „Vorher“ zurück, und nur, wenn das Objekt noch so ist, wie „Nachher“ es zeigt; das wird beim Drücken geprüft.","changes.title.created":"{what} erstellt","changes.title.deleted":"{what} gelöscht","changes.title.changed":"{what} geändert","changes.title.created_named":"{kind} „{name}“ erstellt ({object})","changes.title.deleted_named":"{kind} „{name}“ gelöscht ({object})","changes.title.changed_named":"{kind} „{name}“ geändert ({object})","changes.title.renamed":"{kind} „{before}“ → „{after}“ geändert ({object})","changes.not_made":"— nicht ausgeführt: {reason}","changes.unconfirmed":"— geschrieben, aber nicht bestätigt: {reason}","changes.restored":"— Home Assistant hat ihm zurückgegeben, was es von einem gelöschten Objekt behielt, und es konnte nicht zurückgenommen werden: {reason}","changes.undone":"— rückgängig gemacht","changes.forgotten":"— vergessen","changes.details":"Vorher und nachher","changes.column.before":"Vorher","changes.column.after":"Nachher","changes.button.undo":"Rückgängig machen","changes.button.undoing":"Wird rückgängig gemacht …","changes.button.undo_confirm":"Rückgängig machen bestätigen","changes.button.forget":"Vergessen","changes.button.forgetting":"Wird vergessen …","changes.button.forget_confirm":"Vergessen bestätigen","changes.forget.confirm":"Home Assistant hat {what} nicht mehr. Vergessen schreibt nichts in Home Assistant: Das Objekt verschwindet von der Karte dessen, was ha-airlock geschrieben hat, seine Änderungen bleiben hier als „vergessen“ stehen und lassen sich nicht mehr rückgängig machen. Kommt es zurück, etwa aus einer Sicherung, wird es nicht wieder aufgeführt.","changes.forget.done":"Vergessen: {what}.","changes.undo.deletes":"Rückgängig machen löscht in Home Assistant: {what}.","changes.undo.restores":"Rückgängig machen stellt in Home Assistant den Stand vor der Änderung wieder her: {what}.","changes.undo.empties":"Rückgängig machen lässt dies in Home Assistant ohne Ansichten zurück: {what}. Vor der Änderung hielt Home Assistant keine Konfiguration dafür und zeigte eine selbst erzeugte; Rückgängig machen bringt diese nicht zurück.","changes.check.unchecked":"Konnte nicht mit Home Assistant abgeglichen werden; beim Drücken wird erneut geprüft.","changes.check.not_undoable":"Rückgängig machen nicht angeboten: Diese Änderung kann dieser Server nicht rückgängig machen.","changes.check.rule_label":"Rückgängig machen nicht angeboten: Das Objekt ist ein Label, das die Regeln des Besitzers nennen.","changes.check.in_use":"Rückgängig machen nicht angeboten: Das Objekt wird noch verwendet.","changes.check.gone":"Rückgängig machen nicht angeboten: Home Assistant findet das Objekt nicht mehr.","changes.check.forgotten":"Rückgängig machen nicht angeboten: Das Objekt wurde vergessen.","changes.check.rules_unread":"Rückgängig machen nicht angeboten: Die Regeln des Besitzers können nicht gelesen werden; kein Label wird zurückgeändert.","changes.check.changed_since":"Rückgängig machen nicht angeboten: Das Objekt wurde seitdem in Home Assistant geändert.","changes.check.expired":"Rückgängig machen nicht angeboten: Home Assistant behält nicht mehr, was zum gelöschten Objekt gehörte. Seine Konfiguration steht oben und kann von Hand wieder angelegt werden.","approvals.done.approved":"Freigegeben. Der Aufruf läuft jetzt, wenn die Anwendung noch wartet, sonst sobald sie ihn wiederholt.","approvals.done.denied":"Abgelehnt. Der Aufruf läuft nicht.","approvals.empty":"Kein Aufruf wartet.","approvals.label.state_now":"Zustand jetzt","approvals.label.decided_by":"Entschieden durch","approvals.use.control":"zum Schalten","approvals.use.notify":"zum Senden einer Nachricht","approvals.use.read":"zum Lesen","approvals.label.source":"Quelle","approvals.source_unlisted":"setzt, was die eigene Liste nicht zulässt (eine Quelle oder ein Klangmodus, die der Player nicht aufführt, andere Optionen als die des Helfers), oder die Liste kann nicht gelesen werden","approvals.state_unknown":"unbekannt","approvals.swatch":"Die Farbe {colour}","approvals.verb.creates":"Erstellt","approvals.verb.deletes":"Löscht","approvals.verb.changes":"Ändert","approvals.label.requested_by":"Angefragt von","approvals.label.arguments":"Argumente","approvals.column.now":"Jetzt","approvals.column.after":"Nachher","approvals.note.creation":"Dieses Objekt ist neu: Jeder Wert in der Tabelle wurde von der Anwendung gewählt.","approvals.note.deletion":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.update":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen; die Spalte „Nachher“ ist das, was die Anwendung verlangt. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.summary":"Die fett gedruckte Zeile hat ha-airlock aus den Argumenten geschrieben, nicht die Anwendung. Die Freigabe gilt für genau diesen Aufruf, einmal.","approvals.title.system":"Eine Systemaktion","approvals.note.system":"Sie wirkt auf Home Assistant als Ganzes und kann nicht rückgängig gemacht werden: ha-airlock hält keinen Stand davor fest, und die Seite bietet dafür kein Rückgängig.","clients.done.approved":"Mit dem Profil {profile} freigegeben. Die Anwendung fährt von selbst fort.","clients.done.denied":"Abgelehnt. Die Anwendung wird darüber informiert.","clients.done.revoked":"Zugriff widerrufen. Die Anwendung hat sofort keinen Zugriff mehr.","clients.waiting.heading":"Wartet auf Freigabe","clients.waiting.empty":"Keine Anwendung wartet.","clients.label.identified_by":"Erkannt an","clients.label.answer_to":"Antwort geht an","clients.loopback":"— eine Adresse auf dem Computer, auf dem die Anwendung läuft. Jedes Programm auf diesem Computer kann sich als diese Anwendung ausgeben.","clients.note.approve_only":"Nur freigeben, wenn dies gerade eben selbst gestartet wurde und der Code oben derselbe ist, den der Browser anzeigt.","clients.profile.choose":"auswählen …","clients.note.remote":"Eine Anwendung mit dem Profil remote liest und steuert nur, was eine Regel öffnet, die sie oder das Profil remote nennt. Was eine Regel auch sagt: Sie ändert nie die Konfiguration, startet keine Systemaktion und liest weder Home Assistants Dateien noch Roh-Logs noch die Diagnosen, deren Text nennen kann, wo jemand ist; sie liest keine Entität, die sagt, wo jemand ist, steuert kein Schloss, keine Alarmanlage, kein Garagen-, Tür- oder Tor-Cover, kein Gasventil, keine Einstellung und keinen Knopf eines Geräts, das eines davon trägt, und keinen Text im Passwortmodus, und ihren Ergebnissen fehlen die Attribute, die sagen, wo jemand ist.","clients.unopened":"Keine Regel nennt diese Anwendung oder das Profil remote: Jeder ihrer Aufrufe wird abgelehnt.","clients.approved.heading":"Freigegeben","clients.approved.empty":"Keine Anwendung ist freigegeben.","clients.label.approved":"Freigegeben","clients.label.last_used":"Zuletzt verwendet","clients.revoke.confirm":"Diesen Zugriff widerrufen? Die Anwendung hat sofort keinen Zugriff mehr.","clients.button.revoke":"Widerrufen","clients.button.revoke_access":"Zugriff widerrufen","rules.summary":"{name}: {classes} – {effect}, für {whom}","rules.summary.off":"{summary}, ausgeschaltet","rules.whom.client":"Anwendung {client}","rules.whom.clients":"Anwendungen {client}","rules.whom.profile":"Profil {profile}","rules.whom.profiles":"Profile {profile}","rules.whom.every":"alle lokalen Anwendungen","rules.done.applied.one":"Angewendet: {count} Regel gilt, im Audit-Protokoll aufgezeichnet.","rules.done.applied.other":"Angewendet: {count} Regeln gelten, im Audit-Protokoll aufgezeichnet.","rules.done.accepted":"Akzeptiert: Die gespeicherten Regeln gelten wieder, und die Annahme ist aufgezeichnet.","rules.done.reset":"Zurückgesetzt: Die einzige Regel ist „{name}“, und das Zurücksetzen ist aufgezeichnet.","rules.preset.not_json":"Die Regeln als Text sind kein JSON; korrigiere sie, bevor du eine Vorlage hinzufügst.","rules.preset.no_list":"Die Regeln als Text enthalten keine Liste von Regeln; korrigiere sie, bevor du eine Vorlage hinzufügst.","rules.preset.added":"„{name}“ ist zu deinen Änderungen hinzugefügt. Prüfe sie, um zu sehen, was sich ändert, und wende sie dann an.","rules.broken.title":"Jeder Tool-Aufruf wird abgelehnt.","rules.broken.acceptable":"Unten stehen die gespeicherten Regeln, wie sie gelten würden. Nur akzeptieren, wenn bekannt ist, wer sie geändert hat und warum.","rules.button.accept":"Diese Regeln akzeptieren","rules.button.accept_confirm":"Zum Akzeptieren erneut drücken: Diese Regeln entscheiden jeden Aufruf","rules.broken.unusable":"Die gespeicherte Datei ist nicht verwendbar und kann daher nicht akzeptiert werden. Sie lautet:","rules.button.reset":"Auf „{name}“ zurücksetzen","rules.button.reset_confirm":"Zum Zurücksetzen erneut drücken: Nur „{name}“ bleibt","rules.in_force.one":"{count} Regel gilt. Sie entscheidet jeden Tool-Aufruf; ein Aufruf, auf den sie nicht zutrifft, wird abgelehnt, und eine Liste lässt weg, was sie nicht erlaubt. Eine Konfigurationsänderung braucht immer deine Freigabe, für den Aufruf selbst oder durch eine Arbeitssitzung.","rules.in_force.other":"{count} Regeln gelten. Sie entscheiden jeden Tool-Aufruf, mit der strengsten zutreffenden Wirkung; ein Aufruf, auf den keine Regel zutrifft, wird abgelehnt, und eine Liste lässt weg, was keine Regel erlaubt. Eine Konfigurationsänderung braucht immer deine Freigabe, für den Aufruf selbst oder durch eine Arbeitssitzung.","rules.label.draft":"Regeln als Text (JSON)","rules.button.check":"Prüfen","rules.button.apply":"Anwenden","rules.button.apply_confirm":"Zum Anwenden erneut drücken: Dies lockert die Regeln","rules.button.discard":"Änderungen verwerfen","rules.button.reread":"Regeln neu lesen","rules.note.apply":"Anwenden wird angeboten, sobald die Änderungen geprüft sind, und nur für das Geprüfte. Prüfsumme der geltenden Regeln:","rules.invalid":"Die Änderungen können nicht angewendet werden: {error}","rules.checked.heading":"Was sich durch Anwenden ändert","rules.checked.edited":"Die Regeln wurden nach der Prüfung bearbeitet. Prüfe sie erneut.","rules.checked.stale":"Die geltenden Regeln haben sich geändert, seit diese Seite sie gelesen hat. Verwirf deine Änderungen oder kopiere sie, und gehe von den geltenden Regeln aus.","rules.checked.loosens":"Diese Änderungen lockern die Regeln: Sie lassen Aufrufe laufen, die jetzt abgelehnt werden oder warten.","rules.checked.none":"Keine Regel ändert sich.","rules.checked.added":"Hinzugefügt:","rules.checked.removed":"Entfernt:","rules.checked.changed":"Geändert:","rules.checked.line_loosens":"— lockert","rules.effects.unread":"Was sie für jede Entität ändern, konnte nicht gelesen werden: Home Assistant war nicht lesbar: {reason}. Die Regeln oben werden trotzdem verglichen.","rules.effects.none":"Für die freigegebenen Anwendungen wird keine Entität anders entschieden.","rules.effects.some":"Für die freigegebenen Anwendungen werden diese Entitäten anders entschieden:","rules.effects.column.class":"Zugriffsart","rules.effects.column.from":"Von","rules.effects.column.to":"Zu","rules.effects.column.entities":"Entitäten","rules.effects.more":"{count}: {examples} und {more} weitere","rules.effects.note":"Tools, die keine Entität nennen, werden nur anhand der Regeln oben verglichen.","rules.written.some":"Was ha-airlock geschrieben hat und diese Änderungen anders entscheiden:","rules.written.none":"Nichts, was ha-airlock geschrieben hat, wird durch diese Änderungen anders entschieden.","rules.written.unread":"Was ha-airlock geschrieben hat, konnte unter diesen Änderungen nicht entschieden werden: Home Assistant war nicht lesbar: {reason}. Ob sie es anders entscheiden, ist nicht bekannt.","rules.written.state.allowed":"erlaubt","rules.written.state.flagged":"nicht mehr erlaubt","rules.written.state.undecided":"nicht entschieden","rules.written.undecided":"konnte nicht entschieden werden: {reason}","rules.written.rules":"Regeln: {rules}","rules.presets.heading":"Vorlagen","rules.presets.note":"Eine Vorlage wird zu deinen Änderungen hinzugefügt; prüfe und wende sie an, damit sie gilt.","rules.presets.add":"Hinzufügen","rules.mode.label":"Wie die Regeln bearbeitet werden","rules.mode.form":"Formular","rules.mode.text":"Text","rules.button.new":"Neue Regel","rules.bar.label":"Nicht angewendete Änderungen","rules.bar.draft":"nicht angewendet","rules.bar.none":"Keine offenen Änderungen.","rules.bar.text_only":"Die Regeln als Text sind kein Regelsatz, den das Formular lesen kann; prüfe sie, um zu sehen, warum.","rules.bar.summary.one":"{count} Regel neu oder geändert, {removed} entfernt","rules.bar.summary.other":"{count} Regeln neu oder geändert, {removed} entfernt","rules.filter.search":"Suchen: Name, ID, Bereich, Label …","rules.filter.effect":"Wirkung","rules.filter.effect_all":"Jede Wirkung","rules.filter.class":"Zugriffsart","rules.filter.class_all":"Jede Zugriffsart","rules.filter.changed":"Nur, was nicht angewendet ist","rules.filter.count.one":"{shown} von {count} Regel","rules.filter.count.other":"{shown} von {count} Regeln","rules.column.on":"An","rules.column.rule":"Regel","rules.column.selects":"Gilt für","rules.column.classes":"Zugriffsarten","rules.column.effect":"Wirkung","rules.column.except":"außer {except}","rules.mark.added":"neu","rules.mark.changed":"geändert","rules.form.none":"Wähle eine Regel in der Tabelle oder lege eine neue an.","rules.form.malformed":"Diese Regel lässt sich im Formular nicht bearbeiten: {fields} haben nicht die Form einer Regel. Bearbeite sie als Text; die Prüfung sagt, was falsch ist.","rules.form.unreadable":"Das Formular kann die Regeln nicht lesen ({error}); bearbeite sie als Text.","rules.form.new_name":"Neue Regel","rules.form.name":"Name","rules.form.id":"ID:","rules.form.enabled":"Eingeschaltet","rules.form.whom":"Für","rules.form.whom.every":"Alle lokalen Anwendungen","rules.form.whom.profile":"Profile","rules.form.whom.client":"Anwendungen","rules.form.whom.remote_grant":"(auch ihre Remote-Freigabe)","rules.form.subject":"Gilt für (eine Bedingung genügt)","rules.form.except":"Ausgenommen","rules.form.all":"alles","rules.form.add_condition":"+ Bedingung","rules.form.add_exception":"+ Ausnahme","rules.form.classes":"Zugriffsarten","rules.form.remote_closed":"Dem Profil remote wird nie eine Änderung der Konfiguration, eine Systemaktion oder das Lesen von Dateien gegeben: Für diese Zugriffsarten entscheidet diese Regel nichts.","rules.form.effect":"Wirkung","rules.form.effect_refused":"* Eine gewählte Zugriffsart nimmt diese Wirkung nicht; die Prüfung lehnt die Änderungen ab.","rules.form.whole_refused":"* Eine gewählte Zugriffsart ist eine Systemaktion: Sie hat kein Ziel, das sich auswählen ließe. Die Regel muss für „alles“ gelten, ohne Ausnahme, sonst lehnt die Prüfung die Änderungen ab.","rules.form.remove_rule":"Regel löschen","rules.form.remove_confirm":"Zum Löschen erneut drücken – gilt erst nach „Anwenden“","rules.form.search":"Nach Name oder ID suchen; Enter übernimmt eine ID wie getippt","rules.form.count.one":"{count} Entität","rules.form.count.other":"{count} Entitäten","rules.form.series.one":"{count} Statistik","rules.form.series.other":"{count} Statistiken","rules.form.unknown":"Home Assistant unbekannt","rules.form.remove":"{id} entfernen","rules.form.list.entities":"Entitäten","rules.form.list.domains":"Domänen","rules.form.list.devices":"Geräte","rules.form.list.areas":"Bereiche","rules.form.list.floors":"Etagen","rules.form.list.labels":"Labels","rules.form.list.device_classes":"Geräteklassen","rules.form.list.integrations":"Integrationen","rules.form.list.entity_categories":"Entitätskategorien","rules.form.list.statistics":"Externe Statistiken","in_force.no_client":"Noch ist keine Anwendung freigegeben, daher gelten für keine Regeln.","in_force.label.domain":"Domäne","in_force.loading":"Wird geladen …","in_force.label.list_tools":"Listen-Tools","in_force.no_entity":"Keine Entität trifft zu.","in_force.label.in_registry":"Registriert","in_force.yes":"ja","in_force.no":"nein","in_force.label.devices":"Geräte","in_force.label.floor":"Etage","in_force.label.labels":"Labels","in_force.label.device_class":"Geräteklasse","in_force.label.integration":"Integration","in_force.label.entity_category":"Entitätskategorie","in_force.no_rule":"Keine Regel trifft zu.","what_if.no_client":"Noch ist keine Anwendung freigegeben, daher lässt sich kein Aufruf testen.","what_if.intro":"Was ha-airlock mit einem Aufruf tun würde, nach den geltenden Regeln und Home Assistant, wie es jetzt ist. Nichts läuft, nichts wird angefragt und nichts wird aufgezeichnet.","what_if.label.arguments":"Argumente (JSON)","what_if.button.foresee":"Testen","what_if.not_json":"Die Argumente sind kein JSON.","what_if.asking":"Wird abgefragt …","what_if.outcome.refused":"Abgelehnt, bevor er läuft.","what_if.outcome.filtered":"Läuft; danach entscheidet der Filter jedes Element, die Regeln oben sagen also nur, dass die Liste läuft.","what_if.outcome.approval":"Wartet auf deine Freigabe auf dieser Seite.","what_if.outcome.runs":"Läuft.","what_if.label.kill_switch":"Angehalten","what_if.halted":"Ja: Der Aufruf wird allein deshalb abgelehnt. Unten steht, worauf er trifft, sobald Tool-Aufrufe wieder laufen.","what_if.label.decision":"Entscheidung","what_if.label.outcome":"Ergebnis","what_if.label.record":"Eintrag","what_if.label.changes":"Ändert","common.error.detail":"{message} Ursache: {detail}","error.request.too_large":"Die Anfrage ist zu groß.","error.request.shape":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.request.not_json":"Die Anfrage muss JSON sein.","error.request.not_administrator":"Nur ein Administrator von Home Assistant kann ha-airlock verwalten.","error.request.page_out_of_date":"Die Seite ist veraltet. Öffne ha-airlock erneut.","error.answer_not_encoded":"Die Antwort konnte nicht kodiert werden.","error.home_assistant_unread":"Home Assistant konnte nicht gelesen werden.","error.audit.record_number":"Das ist keine Eintragsnummer.","error.audit.unread":"Das Audit-Protokoll konnte nicht gelesen werden.","error.audit.remove_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.audit.not_removable":"Mit diesem Eintrag endet keine geschlossene Datei des Audit-Logs. Lade die Seite neu.","error.audit.backup":"Es wurde nichts entfernt: Gerade läuft ein Backup. Versuche es danach erneut; läuft keines, starte die App neu.","error.audit.removal_pending":"Es wurde nichts entfernt: Eine Entfernung von mehr Dateien steht im Audit-Log und ist nicht beendet. Entferne bis zu deren Eintrag oder weiter, oder starte die App neu, wenn kein Backup läuft.","error.audit.not_removed":"Die Dateien wurden nicht oder nicht alle entfernt. Sieh im Protokoll der App nach; steht die Entfernung im Audit-Log, beendet sie der nächste Start, bei dem kein Backup läuft.","error.audit.failed":"Das Audit-Protokoll nimmt nach einem fehlgeschlagenen Schreiben keine Einträge mehr an, daher lehnt ha-airlock jeden Schreibvorgang ab, bis es neu gestartet wird. Starte ha-airlock neu; die folgende Ursache sagt, was aus diesem wurde.","error.audit.announcements":"Diese Auswahl für die angekündigten Einträge kennt die Liste nicht.","error.page.limit":"Das ist keine Anzahl von Einträgen je Seite.","error.changes.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.changes.cursor":"Diese Änderung gibt es nicht (mehr).","error.list.cursor":"Die Liste enthält den Eintrag nicht mehr, nach dem diese Seite begann.","error.changes.unknown":"Diese Änderung gibt es nicht (mehr).","error.changes.undone":"Nicht rückgängig gemacht: Die Änderung wurde bereits rückgängig gemacht.","error.changes.not_made":"Nicht rückgängig gemacht: Die Änderung wurde nicht ausgeführt; es gibt nichts rückgängig zu machen.","error.changes.not_undoable":"Nicht rückgängig gemacht: Diese Änderung kann dieser Server nicht rückgängig machen.","error.changes.changed_since":"Nicht rückgängig gemacht: Das Objekt hat sich seitdem geändert.","error.changes.rule_label":"Nicht rückgängig gemacht: Das Objekt ist ein Label, das die Regeln des Besitzers nennen; ha-airlock ändert es nicht.","error.changes.unchecked":"Nicht rückgängig gemacht: Das Objekt konnte nicht aus Home Assistant gelesen werden.","error.changes.in_use":"Nicht rückgängig gemacht: Das Objekt wird noch verwendet.","error.changes.gone":"Nicht rückgängig gemacht: Home Assistant findet das Objekt nicht mehr.","error.changes.expired":"Nicht rückgängig gemacht: Home Assistant behält nicht mehr, was zum gelöschten Objekt gehörte.","error.changes.rules_unread":"Nicht rückgängig gemacht: Die Regeln des Besitzers können nicht gelesen werden; kein Label wird zurückgeändert.","error.changes.failed":"Das Rückgängigmachen meldete ein Problem.","error.changes.forgotten":"Nicht rückgängig gemacht: Das Objekt wurde vergessen.","error.changes.busy":"Nichts getan: Ein anderes Rückgängigmachen oder Vergessen läuft noch. Versuche es gleich noch einmal.","error.changes.not_announced":"Nicht rückgängig gemacht: Das Rückgängigmachen konnte nicht vorab im Audit-Protokoll festgehalten werden; es wurde nichts geändert.","error.forget.forgotten":"Nicht vergessen: Das Objekt wurde bereits vergessen.","error.forget.undone":"Nicht vergessen: Die Änderung wurde rückgängig gemacht.","error.forget.not_forgettable":"Nicht vergessen: Nur die neueste geltende Änderung einer Szene, eines Skripts oder einer Automation kann vergessen werden.","error.forget.not_gone":"Nicht vergessen: Home Assistant hat das Objekt noch.","error.forget.unchecked":"Nicht vergessen: Das Objekt konnte nicht aus Home Assistant gelesen werden.","error.forget.writing":"Nicht vergessen: Ein Schreibvorgang für das Objekt läuft noch.","error.forget.failed":"Das Vergessen meldete ein Problem.","error.forget.not_announced":"Nicht vergessen: Das Vergessen konnte nicht vorab im Audit-Protokoll festgehalten werden; es wurde nichts geändert.","error.opened.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.opened.not_as_shown":"Nichts bestätigt: Eine Entität hat sich erneut geändert oder wartet nicht mehr. Sieh dir die Liste noch einmal an.","error.opened.unrecorded":"Nichts bestätigt: Es konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.decision_unrecorded":"Die Entscheidung konnte nicht aufgezeichnet werden und ist nicht wirksam geworden.","error.approvals.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.approvals.gone":"Dieser Aufruf ist abgelaufen oder wurde bereits entschieden.","error.clients.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.clients.profile":"Wähle das Profil, mit dem die Anwendung freigegeben wird.","error.clients.gone":"Diese Anfrage ist abgelaufen oder wurde bereits entschieden.","error.clients.grant_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.clients.grant_gone":"Diese Anwendung ist nicht mehr freigegeben.","error.clients.revoke_unsaved":"Der Zugriff ist jetzt beendet, aber das konnte nicht aufgezeichnet oder gespeichert werden. Startet ha-airlock neu, bevor es wieder schreiben kann, kann die Anwendung ihren Zugriff zurückerhalten: Prüfe das Protokoll der App und sieh dir diese Liste nach einem Neustart an.","error.in_force.client_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.client_unknown":"Keine freigegebene Anwendung hat diese ID.","error.in_force.client_profiles":"Die Anwendung hat Freigaben mit verschiedenen Profilen; wähle eines davon.","error.in_force.entity_shape":"Das ist keine Entitäts-ID.","error.in_force.entity_unknown":"Home Assistant kennt diese Entität nicht.","error.names.kind":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.class":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.group":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.rules.not_in_force":"ha-airlock lehnt jeden Aufruf ab: Seine Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.too_long":"Die Regeln sind länger als {limit} Bytes.","error.rules.stale_draft":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Prüfe deine Änderungen erneut.","error.rules.stale":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Sieh sie dir erneut an.","error.rules.invalid":"Nichts geändert: Die Regeln sind nicht gültig.","error.rules.not_checked":"Nichts geändert: Die Änderungen wurden nicht gegen die geltenden Regeln geprüft. Prüfe sie erneut.","error.rules.loosen":"Nichts geändert: Die Änderungen lockern die Regeln. Prüfe sie und sieh dir zuerst an, was sie öffnen.","error.rules.shown_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.rules.in_order":"Nichts geändert: Die gespeicherten Regeln sind in Ordnung.","error.rules.broken":"Nichts geändert: Die gespeicherten Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.failed":"Die Regeln meldeten ein Problem.","error.restore.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.restore.not_pending":"Diese Wiederherstellung wurde bereits bestätigt, oder es folgte eine weitere. Lade die Seite neu.","error.restore.unrecorded":"Nicht bestätigt: Es konnte nicht aufgezeichnet werden. Prüfe das Protokoll der App.","app.restored.text":"Die Daten von ha-airlock stammen aus einem Backup ({time}). Der Zugriff aller Anwendungen wurde beendet: Gib die wieder frei, die du noch nutzt. Regeln, Audit-Log und ob Tool-Aufrufe angehalten sind, kommen aus dem Backup; prüfe die Regeln. Dieser Hinweis erscheint auch einmal nach dem Update von einer Version vor 0.112.0.","app.restored.log_begun":"Das Audit-Log von ha-airlock wurde beiseitegelegt oder entfernt, und ein neues wurde begonnen ({time}). Welche Anwendungen widerrufen waren, wusste nur das alte Log. Deshalb wurde der Zugriff aller Anwendungen beendet: Gib die wieder frei, die du noch nutzt. Jeder Tool-Aufruf wird abgelehnt, bis du die Regeln annimmst oder zurücksetzt, und der aufgezeichnete Verlauf von Entitäten von vor diesem Zeitpunkt wird nicht mehr herausgegeben.","app.restored.acknowledge":"Ich habe es geprüft","error.halt.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.halt.engaged_unrecorded":"Jetzt angehalten, aber das konnte nicht aufgezeichnet oder gespeichert werden: Ein Neustart kann es aufheben. Prüfe das Protokoll der App.","error.halt.release_unrecorded":"Weiter angehalten: Das Fortsetzen konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App und setze dann erneut fort.","error.halt.press_unrecorded":"Nicht angehalten, aber der Druck konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.preferences.language_unknown":"Wähle Englisch, Deutsch oder die Sprache des Browsers.","error.preferences.none":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.preferences.appearance_unknown":"Wähle hell, dunkel oder die Einstellung des Browsers.","error.preferences.unstored":"Die Wahl konnte nicht gespeichert werden. Prüfe das Protokoll der App.","error.filters.view":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.filters.name":"Ein gespeicherter Filter braucht einen Namen mit höchstens 64 Zeichen.","error.filters.query":"Der Filter ist zu lang oder keine Abfrage einer Liste.","error.filters.too_many":"Eine Liste behält höchstens 20 gespeicherte Filter. Entferne zuerst einen.","error.filters.unknown":"Es gibt keinen gespeicherten Filter mit diesem Namen.","error.session.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.session.invalid":"Es wurde keine Arbeitssitzung geöffnet: Wähle aus, was sie abdeckt, und bleib in den angebotenen Grenzen.","error.session.open":"Es wurde keine Arbeitssitzung geöffnet: Es ist schon eine offen.","error.session.unreviewed":"Es wurde keine Arbeitssitzung geöffnet: Sieh dir zuerst an, was die letzte geändert hat, und bestätige sie.","error.session.halted":"Es ist keine Arbeitssitzung offen: ha-airlock ist angehalten. Gib es zuerst wieder frei.","error.session.rules":"Es ist keine Arbeitssitzung offen: Die Regeln sind nicht in Ordnung oder wurden gerade geändert.","error.session.client":"Es ist keine Arbeitssitzung offen: Die Anwendung ist nicht mit dem Profil local freigegeben.","error.session.unrecorded":"Es wurde keine Arbeitssitzung geöffnet: Sie konnte nicht aufgezeichnet werden. Prüfe das Protokoll der App.","error.session.gone":"Diese Arbeitssitzung ist schon beendet.","error.session.end_unrecorded":"Die Arbeitssitzung ist beendet, das konnte aber nicht aufgezeichnet werden. Prüfe das Protokoll der App.","error.session.not_pending":"Diese Arbeitssitzung wartet nicht auf eine Bestätigung. Lade die Seite neu.","error.session.review_unrecorded":"Nicht bestätigt: Es konnte nicht aufgezeichnet werden. Prüfe das Protokoll der App.","error.what_if.shape":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.what_if.tool_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.what_if.arguments_not_object":"Die Argumente müssen ein JSON-Objekt sein.","notice.not_confined":"ha-airlock läuft ohne sein AppArmor-Profil (der Kernel meldet: {label}). Das Profil hält den Server, sollte er übernommen werden, davon ab, außerhalb seines Datenordners zu schreiben und Programme auszuführen. Prüfe, ob AppArmor auf dem Host aktiv und der Schutzmodus der App eingeschaltet ist.","notice.policy_file":"Die Richtliniendatei {path} wird nicht mehr gelesen: Die Regeln auf dieser Seite entscheiden, was eine Anwendung darf. Entferne die Datei, sobald deine Regeln stehen.","stop.unauthenticated":"der Aufrufer ist nicht angemeldet","stop.halted":"ha-airlock ist angehalten","stop.rate_limited":"die Anwendung hat zu viele Aufrufe gesendet","stop.rules_broken":"die Regeln sind nicht die zuletzt aufgezeichneten","stop.unknown_tool":"dieses Tool gibt es nicht","stop.undeclared_change":"das Tool erklärt nicht, was es ändert","stop.restored_entry":"Home Assistant hat der Neuanlage zurückgegeben, was es von einem gelöschten Objekt behielt, oder sie konnte nicht zurückgelesen werden","stop.undeclared_action":"das Tool erklärt nicht, was es tut","stop.remote_profile":"steht nur einer Anwendung mit dem Profil local offen","stop.undeclared_endpoint":"das Tool wollte Home Assistant eine Anfrage senden, die es nicht erklärt","stop.undeclared_subjects":"das Tool erklärt nicht, worum es geht","stop.own_app_unknown":"die eigenen Entitäten der App lassen sich nicht unterscheiden","stop.own_app":"die Entität gehört zur App von ha-airlock selbst","stop.forwards":"die Entität wirkt beim Steuern auf andere Entitäten","stop.hassio_entity":"die Entität gehört zur Integration hassio, die Apps startet und stoppt","stop.lineage_unknown":"es wird kein Protokoll entfernter Entitäten geführt, daher ist der Verlauf einer entfernten Entität nicht von dem dieser zu unterscheiden","stop.unregistered":"die Entität hat keinen Eintrag in der Entitäten-Registry von Home Assistant, daher ist nicht lesbar, worauf sie wirkt","stop.invalid_arguments":"die Argumente sind nicht gültig","stop.unresolved":"die Betroffenen konnten nicht gelesen werden","stop.shape_mismatch":"das Ergebnis hat nicht die erklärte Form","stop.filtered":"die Regeln haben Einträge der Liste ausgelassen","stop.too_large":"die Änderung ist zu groß, um sie dem Besitzer vorzulegen","stop.rule_label":"die Änderung betrifft ein Label, das die Regeln des Besitzers nennen, oder ein solches Label lässt sich nicht prüfen","stop.content_unchecked":"ha-airlock kann nicht lesen, was diese Konfiguration tun würde","stop.never_service":"es ruft einen Dienst auf, den ha-airlock nie aufruft, was auch immer die Regeln sagen","stop.content_refused":"die Konfiguration enthält etwas, das ha-airlock nicht schreibt","stop.presence":"die Entität sagt, wo jemand ist: steht nur einer Anwendung mit dem Profil local offen","stop.secret_state":"die Entität ist ein Text im Passwortmodus oder nicht sicher im Textmodus: ihren Zustand, ein Passwort, liest keine Anwendung","stop.lock_minimum":"die Konfiguration nennt ein Schloss, eine Alarmanlage, ein Garagen-, Tür- oder Tor-Cover, ein Gasventil, eine Einstellung oder einen Knopf eines Geräts, das eines davon hat, oder einen Text im Passwortmodus","stop.unsupported":"die Entität nennt die Funktion nicht, die der Dienst braucht, Home Assistant würde ihn ablehnen","stop.unknown_entity":"die Konfiguration nennt eine Entität, die Home Assistant nicht kennt","stop.undo":"ein Rückgängigmachen","stop.forget":"ein Vergessen","written.note":"Szenen, Skripte, Automationen und Dashboards, die ha-airlock geschrieben hat und die noch stehen, jeweils gegen die geltenden Regeln geprüft, wie ein erneutes Schreiben geprüft würde. „Nicht mehr erlaubt“ ändert nichts in Home Assistant: Was geschrieben wurde, wirkt weiter, bis du es rückgängig machst oder änderst.","written.empty":"ha-airlock hat keine Szene, kein Skript und keine Automation geschrieben, die noch steht.","written.title":"{kind} {what}","written.title_named":"{kind} „{name}“ ({what})","written.state.allowed":"von den geltenden Regeln erlaubt","written.state.flagged":"nicht mehr erlaubt: die geltenden Regeln würden es verweigern","written.state.undecided":"nicht entschieden","written.denied":"verweigert durch {rules}","written.no_rule":"keine Regel erlaubt es","written.at":"bei {place}","written.object_unknown":"Seine Entität ist nie bekannt geworden; sein Inhalt wurde entschieden, das Objekt selbst nicht.","written.changed_since":"In Home Assistant geändert, seit ha-airlock es geschrieben hat; ein Rückgängigmachen würde verweigert.","written.details":"Wie geschrieben und wie es jetzt ist","written.column.written":"Wie geschrieben","written.column.now":"Jetzt","written.load":"Erneut prüfen","written.changed_since_fields":"In Home Assistant geändert, seit ha-airlock es geschrieben hat (Felder: {fields}); ein Rückgängigmachen würde verweigert.","written.flagged_count":"{count} nicht mehr erlaubt","opened.note":"Entitäten, die eine Änderung in Home Assistant (eine neue Entität, ein Wechsel in einen Bereich, ein Label) einer Anwendung unter den geltenden Regeln geöffnet hat; bestätige jede, sobald du sie angesehen hast.","opened.load":"Erneut lesen","opened.acknowledge":"Bestätigen","opened.acknowledge_all":"Alle angezeigten bestätigen","opened.done":"Bestätigt: {count}.","opened.new":"neu","opened.rules":"Regeln: {rules}","opened.empty":"Keine Änderung in Home Assistant hat etwas geöffnet.","opened.empty_since":"Keine Änderung in Home Assistant hat etwas geöffnet seit","opened.since":"seit","opened.state.title":"Die Register von Home Assistant werden nicht beobachtet","opened.state.starting":"Noch nicht gelesen: Was eine Änderung in Home Assistant geöffnet hat, ist noch nicht bekannt.","opened.state.behind":"Die Verbindung zu Home Assistant ist unterbrochen; eine Änderung kann unbemerkt geblieben sein","opened.state.unreadable":"Die Register von Home Assistant können nicht gelesen werden; eine Änderung kann unbemerkt geblieben sein.","stop.client_unknown":"die Anwendung, die es geschrieben hat, ist nicht mehr zugelassen","label.named":"„{name}“","label.effect.allow":"Erlauben","label.effect.ask":"Nachfragen","label.effect.deny":"Ablehnen","label.class.read":"Lesen","label.class.control":"Steuern","label.class.diagnose":"Diagnose","label.class.files":"Konfigurationsdateien lesen","label.class.configure":"{kinds} ändern","label.class.system:backup":"Backup starten","label.class.system:restart":"Home Assistant Core neu starten","label.class.system:app":"Eine App starten, stoppen oder neu starten","label.class.system:update":"Ein Update einer App oder von Core installieren","label.kind.helper":"Helfer","label.kind.area":"Bereich","label.kind.label":"Label","label.kind.entity":"Entität","label.kind.scene":"Szene","label.kind.script":"Skript","label.kind.automation":"Automation","label.kind.dashboard":"Dashboard","label.kinds.helper":"Helfer","label.kinds.area":"Bereiche","label.kinds.label":"Labels","label.kinds.entity":"Entitäten","label.kinds.scene":"Szenen","label.kinds.script":"Skripte","label.kinds.automation":"Automationen","label.kinds.dashboard":"Dashboards","label.event.tool_call":"Tool-Aufruf","label.event.client_approved":"Anwendung freigegeben","label.event.client_denied":"Anwendung abgelehnt","label.event.action_approved":"Aufruf freigegeben","label.event.action_denied":"Aufruf abgelehnt","label.event.action_expired":"Freigabe abgelaufen","label.event.kill_switch":"Anhalten","label.event.grant_revoked":"Zugriff widerrufen","label.event.registry_opened":"Durch eine Änderung in Home Assistant geöffnet","label.event.registry_acknowledged":"Öffnung bestätigt","label.event.registry_baseline":"Ausgangsstand der Register erfasst","label.event.rules":"Regeln","label.event.segment_closed":"Datei des Audit-Logs geschlossen","label.event.segment_opened":"Nächste Datei des Audit-Logs","label.event.carried":"Übernommener Eintrag","label.event.segments_missing":"Dateien des Audit-Logs fehlen","label.event.segments_removed":"Dateien des Audit-Logs entfernt","label.event.change_undone":"Änderung rückgängig gemacht","label.event.change_not_undone":"Änderung nicht rückgängig gemacht","label.event.change_forgotten":"Objekt vergessen","label.event.change_not_forgotten":"Objekt nicht vergessen","label.event.change_undo_failed":"Rückgängig machen fehlgeschlagen","label.event.provisioning":"Anlegen des eigenen Benutzers","label.event.outcome_unknown":"Ausgang unbekannt","label.event.data_restored":"Daten wiederhergestellt oder Audit-Log neu begonnen","label.announced.tool_call":"Tool-Aufruf angekündigt","label.announced.change_undone":"Rückgängigmachen angekündigt","label.announced.change_forgotten":"Vergessen angekündigt","label.announced.provisioning":"Anlegen des eigenen Benutzers angekündigt","label.announced_as":"Angekündigt: {event}","label.decision.denied":"abgelehnt","label.decision.approved":"freigegeben","label.decision.expired":"abgelaufen","label.decision.engaged":"angehalten","label.decision.released":"fortgesetzt","label.decision.filtered":"gefiltert","label.decision.undo":"rückgängig gemacht","label.decision.forget":"vergessen","label.decision.bootstrap":"erster Start","label.decision.created":"erstellt","label.decision.applied":"angewendet","label.decision.accepted":"akzeptiert","label.decision.reset":"zurückgesetzt","label.decision.profile":"Profil {profile}","preset.read-everything.name":"Alles lesen","preset.read-everything.description":"Jede Anwendung mit dem Profil local liest jede Entität und diagnostiziert das System. Wird das Lesen einer Entität abgelehnt, steht ihr Name trotzdem im freien Text einer Diagnose.","preset.control-lights-and-switches.name":"Lichter und Schalter steuern","preset.control-lights-and-switches.description":"Jede Anwendung mit dem Profil local schaltet jedes Licht und jeden Schalter, ohne nachzufragen.","preset.configure-helpers.name":"Helfer ändern","preset.configure-helpers.description":"Jede Anwendung mit dem Profil local darf eine Änderung an einem Helfer vorschlagen; jede braucht deine Freigabe.","session.title":"Arbeitssitzung","session.about":"In einer Arbeitssitzung tut eine Anwendung, was du hier auswählst, ohne dich jedes Mal zu fragen. Die Regeln entscheiden weiter über jeden Aufruf, alles wird aufgezeichnet, und danach siehst du, was getan wurde, und kannst die Änderungen rückgängig machen.","session.choose":"Anwendung wählen","session.no_client":"Keine Anwendung ist mit dem Profil local freigegeben, also gibt es keine, für die du eine Arbeitssitzung öffnen könntest.","session.scope.registries":"Helfer, Bereiche, Labels und Namen","session.scope.registries.about":"Anlegen und ändern; löschen nur, was die Arbeitssitzung angelegt hat.","session.scope.dashboards":"Dashboards","session.scope.dashboards.about":"Anlegen und ändern; löschen nur, was die Arbeitssitzung angelegt hat.","session.scope.acting":"Szenen, Skripte und Automationen","session.scope.acting.about":"Anlegen; ändern und löschen, was die Arbeitssitzung angelegt hat. Sie wirken weiter, wenn sie beendet ist. Das Ausführen wartet weiter auf dich.","session.scope.existing":"Auch vorhandene Szenen, Skripte und Automationen","session.scope.existing.about":"Ändern und löschen, was schon da war. Eine fehlgeleitete Anwendung kann eine Automation wirkungslos machen, die dein Zuhause schützt, und du siehst es erst danach.","session.scope.backup":"Ein Backup","session.scope.backup.about":"Einmal ein Backup mit den in Home Assistant gespeicherten Einstellungen anlegen.","session.scope.control":"Schalten, wo deine Regeln nachfragen","session.scope.control.about":"Eine Entität direkt steuern, ohne dich zu fragen. Es wirkt sofort und lässt sich nicht rückgängig machen.","session.scope.apps.one":"Apps starten, stoppen und neu starten: {count} gewählt","session.scope.apps.other":"Apps starten, stoppen und neu starten: {count} gewählt","session.scope.apps.about":"Höchstens 10-mal, nur die hier gewählten Apps. Es lässt sich nicht rückgängig machen.","session.scope.apps_named":"Starten und Stoppen von {apps}","session.no_apps":"Home Assistant nennt keine App.","session.still_asks":"Das wartet weiter auf dich: Schlösser, Alarmanlagen und Ähnliches; Updates und ein Neustart von Home Assistant; das Ausführen von Szenen, Skripten und Automationen; ein Skript oder eine Automation, die eine Nachricht sendet oder eine Entität verwendet, bei der deine Regeln nachfragen; das Löschen von allem anderen, was schon da war; und jede Änderung, die ändern könnte, was deine Regeln entscheiden.","session.label.minutes":"Minuten (höchstens {max})","session.label.writes":"Aufrufe (höchstens {max})","session.label.scope":"Umfasst","session.label.opened":"Geöffnet","session.label.until":"Endet spätestens","session.label.ended":"Beendet","session.label.used":"Aufrufe","session.label.refused":"Abgelehnte Aufrufe","session.used_of":"{used} von {writes}","session.idle.one":"oder in {count} Minute ohne weiteren Aufruf","session.idle.other":"oder in {count} Minuten ohne weiteren Aufruf","session.changes":"Was sie bisher getan hat, Neuestes zuerst:","session.no_changes":"Es wurde nichts getan.","session.label.automations":"Neue Automationen (höchstens {max})","session.label.existing":"Vorhandene geändert oder gelöscht (höchstens {max})","session.used.automations":"{used} von {max} neuen Automationen","session.used.existing":"{used} von {max} vorhandenen","session.made.acting":"Was von selbst wirkt: Szenen, Skripte und Automationen","session.made.quiet":"Was sonst geändert wurde","session.made.acts":"Was sich nicht rückgängig machen lässt","session.act.done":"Ausgeführt","session.act.open":"Noch nicht fertig, oder der Ausgang ist nicht bekannt","session.button.open":"Arbeitssitzung öffnen","session.button.end":"Jetzt beenden","session.button.acknowledge":"Ich habe es angesehen","session.button.undo":"Alles rückgängig machen","session.button.undo_confirm":"Ja, alles rückgängig machen","session.button.busy":"Läuft …","session.undo_confirm":"Jede Änderung dieser Arbeitssitzung wird rückgängig gemacht, Neuestes zuerst. Was seitdem geändert wurde, bleibt, wie es ist, ebenso, was sich nicht rückgängig machen lässt.","session.undone.one":"{count} Änderung rückgängig gemacht.","session.undone.other":"{count} Änderungen rückgängig gemacht.","session.undone_differs.one":"Bei {count} davon hat Home Assistant nicht alles zurückgegeben; das Audit-Protokoll sagt, was.","session.undone_differs.other":"Bei {count} davon hat Home Assistant nicht alles zurückgegeben; das Audit-Protokoll sagt, was.","session.undone_left.one":"{count} wurde nicht rückgängig gemacht; mach sie einzeln rückgängig, um zu sehen, warum.","session.undone_left.other":"{count} wurden nicht rückgängig gemacht; mach eine einzeln rückgängig, um zu sehen, warum.","session.acknowledged":"Erledigt. Du kannst eine weitere Arbeitssitzung öffnen.","session.review.about":"Diese Arbeitssitzung ist beendet. Sieh dir an, was sie getan hat; du kannst jede Änderung einzeln oder alle rückgängig machen. Eine weitere lässt sich erst öffnen, wenn du diese bestätigt hast.","session.bar.title":"Eine Arbeitssitzung ist offen","session.bar":"{application}: {scope}. Noch {minutes} Min., noch {writes} Aufrufe möglich.","session.bar.link":"Anzeigen","session.bar.review":"Eine Arbeitssitzung ist beendet und wartet darauf, dass du dir ansiehst, was sie geändert hat.","session.reason.time":"Die Zeit war um.","session.reason.idle":"Es wurde zu lange nichts getan.","session.reason.clock":"Die Uhr wurde zurückgestellt.","session.reason.administrator":"Ein Administrator hat sie beendet.","session.reason.denied":"Ein Administrator hat einen Aufruf der Anwendung abgelehnt.","session.reason.refused":"Zu viele Aufrufe der Anwendung wurden abgelehnt.","session.reason.kill_switch":"ha-airlock wurde angehalten.","session.reason.rules":"Die Regeln wurden geändert.","session.reason.revoked":"Der Zugriff der Anwendung wurde widerrufen.","session.reason.profile":"Die Anwendung hat ein anderes Profil bekommen.","session.reason.restart":"ha-airlock wurde neu gestartet.","label.event.session_opened":"Arbeitssitzung geöffnet","label.event.session_ended":"Arbeitssitzung beendet","label.event.session_reviewed":"Arbeitssitzung bestätigt","audit.label.session":"Arbeitssitzung","changes.in_session":"in einer Arbeitssitzung","what_if.outcome.in_session":"Läuft: Die offene Arbeitssitzung deckt es ab."};var ut={"common.cancel":"Cancel","common.sending":"Sending …","common.approve":"Approve","common.deny":"Deny","common.by":"by {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Field","common.label.application":"Application","common.label.tool":"Tool","common.label.profile":"Profile","common.label.rules":"Rules","common.label.area":"Area","common.label.entity":"Entity","common.label.app":"App","common.label.waiting_since":"Waiting since","common.error.status":"The server answered {status}.","app.card.approvals":"Waiting for your approval","app.card.clients":"Applications","app.card.rules":"Rules","app.card.in_force":"What an application may do","app.card.what_if":"Test a call","app.card.written":"Written to Home Assistant","app.card.changes":"Configuration changes","app.card.audit":"Audit log","app.label.state":"State","app.label.version":"Version","app.label.rules_broken":"Rules broken","app.label.rules_checksum":"Checksum of the rules","app.label.page":"Checksum of the page","app.label.confinement":"AppArmor","app.confinement.unknown":"unknown","app.label.language":"Language","app.language.browser":"As the browser","app.language.en":"English","app.language.de":"Deutsch","app.label.appearance":"Appearance","app.appearance.browser":"As the browser","app.appearance.light":"Light","app.appearance.dark":"Dark","app.state.halted":"Halted: every tool call is refused","app.state.running":"Running","app.button.halt":"Halt all tool calls","app.button.release":"Release","app.button.release_confirm":"Press again to release: tools run again","app.notice.flagged.one":"{count} item ha-airlock wrote is no longer allowed by the rules in force. It still runs until you undo or change it.","app.notice.flagged.other":"{count} items ha-airlock wrote are no longer allowed by the rules in force. They still run until you undo or change them.","app.notice.flagged_link":"Show them","nav.label":"Areas of ha-airlock","nav.overview":"Overview","nav.approvals":"Approvals","nav.activity":"Activity","nav.rules":"Rules","nav.access":"Access","nav.applications":"Applications","nav.settings":"Settings","nav.badge.draft":"not applied","overview.waiting.one":"call waits for your approval","overview.waiting.other":"calls wait for your approval","overview.flagged.one":"of {total} written items is no longer allowed","overview.flagged.other":"of {total} written items are no longer allowed","overview.calls.one":"tool call recorded","overview.calls.other":"tool calls recorded","overview.denied.one":"tool call denied by the rules","overview.denied.other":"tool calls denied by the rules","overview.rules.one":"rule in force","overview.rules.other":"rules in force","overview.latest":"Latest records","overview.to_activity":"All activity","list.search":"Search","list.loading":"Loading …","list.value.none":"(none)","list.facet.none":"No values.","list.facet.rule":"Rule","list.facet.kind":"Kind","list.facet.state":"State","list.filter.remove":"Remove this filter","list.filter.clear":"Clear all filters","list.saved.label":"Saved:","list.saved.delete":"Delete the saved filter {name}","list.saved.name":"Name of the filter","list.saved.store":"Save","list.saved.save":"Save this filter","list.empty_filtered":"Nothing matches the filter.","list.empty_older":"Nothing older.","list.count":"{from}–{to} of {total}","list.newer":"Newer","list.older":"Older","list.page_size":"Entries per page","list.per_page":"{count} per page","list.change_state.made":"made","list.change_state.failed":"not made","list.change_state.undone":"undone","list.change_state.forgotten":"forgotten","list.change_state.unconfirmed":"not confirmed","list.change_state.restored":"deleted entry given back","audit.label.arguments":"Arguments","audit.label.duration":"Duration","audit.label.diff":"Change","audit.label.files":"Configuration files","audit.file.read":"read {path}: {bytes} bytes, {redactions} values redacted","audit.file.list":"listed {path}: {shown} shown, {hidden} hidden by the floor","audit.file.root":"the configuration folder","audit.label.rules_hash":"Checksum of the rules","audit.label.hash":"Checksum of the record","in_force.facet.effect":"Effect","in_force.label.class":"Type of access","in_force.label.group":"Group by","in_force.group.area":"area","in_force.group.domain":"domain","in_force.group.none":"no grouping","in_force.group.no_area":"No area","cell.no_rule":"no rule","cell.raised":"raised","cell.by_content":"and by what it does, at the call","cell.stop":"stop: {stop}","audit.broken.title":"The audit log is not intact.","audit.broken.detail":"{reason}. The records below are the ones before the break.","audit.intact.one":"The log is complete and unchanged ({count} record checked).","audit.intact.other":"The log is complete and unchanged ({count} records checked).","audit.note":"Times are shown in this browser's time zone; point at one to see it in UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in full.","audit.intact_part.one":"The record read for this page is unchanged ({count} record checked, {first} to {last}).","audit.intact_part.other":"The records read for this page are complete and unchanged ({count} records checked, {first} to {last}).","audit.count":"{shown} shown, {total} match in the records {first} to {last}","audit.segments.one":"The log is kept in {count} file","audit.segments.other":"The log is kept in {count} files","audit.segments.note":"A file that has grown is closed and the log goes on in the next. What is still in force, such as the rules, a halt and ended approvals, is carried over, so nothing changes when an old file is gone. All closed files are checked once after each start.","audit.segments.wrong":"A file of the audit log is broken or gone.","audit.segments.records":"Records {first} to {last}","audit.segments.from":"Records from {first}","audit.segments.size":"{size} MiB","audit.segments.active":"in use, checked","audit.segments.unchecked":"not checked yet since the start","audit.segments.verified":"checked, unchanged","audit.segments.broken":"not intact","audit.segments.missing":"gone, and no record says who removed it","audit.segments.removed":"removed by {by}, see record {record}","audit.segments.gone_before":"Records {first} to {last} were missing before","audit.remove.button":"Remove up to here","audit.remove.confirm":"All files up to record {last} are deleted for good, with every record in them. What is still in force stays, and the removal is recorded with your user ID. Copy the files first if you may need them: they can still be checked on their own.","audit.remove.button_confirm":"Delete these files","audit.remove.done":"The files up to record {last} were removed.","audit.label.carried":"Carried over","audit.column.event":"Event","audit.column.result":"Result","audit.filter.writes_once":"Each write once","audit.empty":"Nothing is recorded yet.","audit.omitted":"{count} omitted","audit.omitted_by.rules":"{count} by the rules","audit.omitted_by.removed":"{count} removed since","audit.omitted_by.secret_state":"{count} password","audit.omitted_by.presence":"{count} where someone is","audit.omitted_by.unregistered":"{count} not registered","audit.omitted_by.no_entity":"{count} about no entity","audit.omitted_by.cut":"{count} from before the entity of today","audit.omitted_by.own_app":"{count} own App","audit.duration":"{ms} ms","audit.label.decision":"Decision","audit.label.tool":"Tool","audit.label.outcome":"Outcome","audit.label.announced":"Announced as","audit.label.announced_arguments":"Announced arguments","audit.pair.record":"Record {seq}","audit.pair.record_event":"Record {seq}: {event}","audit.pair.none":"None recorded yet.","audit.mark.announced":"outcome in record {seq}","audit.mark.open":"no outcome yet","audit.mark.unknown":"outcome not known","audit.mark.outcome":"announced as record {seq}","audit.unknown.title":"A write's outcome is not known.","audit.unknown.one":"{count} write was announced and its outcome is not known: Home Assistant did not answer, or the server stopped before it could record it. Check in Home Assistant whether it was made.","audit.unknown.other":"{count} writes were announced and their outcome is not known: Home Assistant did not answer, or the server stopped before it could record them. Check in Home Assistant whether they were made.","audit.unknown.link":"Show these records","audit.open.one":"{count} write is announced and has no outcome yet: record {records}.","audit.open.other":"{count} writes are announced and have no outcome yet: records {records}.","changes.done":"Undone. The object is as it was before the change.","changes.done_differs":"Undone. Home Assistant did not give back: {fields}.","changes.kept.title":"Kept by Home Assistant, given back on undo","changes.kept.unrecorded":"What Home Assistant kept beside this object, such as its labels and its area, was not recorded with this deletion. Check them after an undo.","changes.kept.column.value":"Value","changes.referrers.title":"Refers to it (not changed)","changes.referrers.none":"Nothing refers to it.","changes.empty":"No configuration was changed through ha-airlock.","changes.note":`Times are shown in this browser's time zone; point at one to see it in UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.`,"changes.title.created":"Created {what}","changes.title.deleted":"Deleted {what}","changes.title.changed":"Changed {what}","changes.title.created_named":'{kind} "{name}" created ({object})',"changes.title.deleted_named":'{kind} "{name}" deleted ({object})',"changes.title.changed_named":'{kind} "{name}" changed ({object})',"changes.title.renamed":'{kind} "{before}" → "{after}" changed ({object})',"changes.not_made":"— not made: {reason}","changes.unconfirmed":"— written, but not confirmed: {reason}","changes.restored":"— Home Assistant gave it what it kept of a deleted object, and it could not be taken back: {reason}","changes.undone":"— undone","changes.forgotten":"— forgotten","changes.details":"Before and after","changes.column.before":"Before","changes.column.after":"After","changes.button.undo":"Undo","changes.button.undoing":"Undoing …","changes.button.undo_confirm":"Confirm undo","changes.button.forget":"Forget","changes.button.forgetting":"Forgetting …","changes.button.forget_confirm":"Confirm forget","changes.forget.confirm":"Home Assistant no longer holds {what}. Forgetting it writes nothing to Home Assistant: the object leaves the card of what ha-airlock wrote, its changes stay here, shown as forgotten, and can no longer be undone. If it comes back, from a backup say, it is not listed again.","changes.forget.done":"Forgotten: {what}.","changes.undo.deletes":"Undo deletes this in Home Assistant: {what}.","changes.undo.restores":"Undo puts this back in Home Assistant as it was before the change: {what}.","changes.undo.empties":"Undo leaves this in Home Assistant without views: {what}. Before the change Home Assistant held no configuration for it and showed one it generated; undo does not bring that back.","changes.check.unchecked":"Could not be checked against Home Assistant; the undo checks again when pressed.","changes.check.not_undoable":"Not offered for undo: this server cannot take this change back.","changes.check.rule_label":"Not offered for undo: the object is a label the owner's rules name.","changes.check.in_use":"Not offered for undo: the object is still in use.","changes.check.gone":"Not offered for undo: Home Assistant does not find the object any more.","changes.check.forgotten":"Not offered for undo: the object was forgotten.","changes.check.rules_unread":"Not offered for undo: the owner's rules cannot be read, so no label is changed back.","changes.check.changed_since":"Not offered for undo: the object has changed in Home Assistant since.","changes.check.expired":"Not offered for undo: Home Assistant no longer keeps what belonged to the deleted object. Its configuration is shown above and can be created again by hand.","approvals.done.approved":"Approved. The call runs now if the application is still waiting, otherwise when it repeats the call.","approvals.done.denied":"Denied. The call does not run.","approvals.empty":"No call is waiting.","approvals.label.state_now":"State now","approvals.label.decided_by":"Decided by","approvals.use.control":"to switch it","approvals.use.notify":"to send it a message","approvals.use.read":"to read it","approvals.label.source":"Source","approvals.source_unlisted":"sets what its own list does not allow (a source or a sound mode the player does not list, options other than the helper's), or its list cannot be read","approvals.state_unknown":"not known","approvals.swatch":"The colour {colour}","approvals.verb.creates":"Creates","approvals.verb.deletes":"Deletes","approvals.verb.changes":"Changes","approvals.label.requested_by":"Requested by","approvals.label.arguments":"Arguments","approvals.column.now":"Now","approvals.column.after":"After","approvals.note.creation":"This object is new: every value in the table was chosen by the application.","approvals.note.deletion":'The column "Now" was read from Home Assistant by ha-airlock. If the object changes before the call runs, the approval does not apply.',"approvals.note.update":'The column "Now" was read from Home Assistant by ha-airlock; the column "After" is what the application asks for. If the object changes before the call runs, the approval does not apply.',"approvals.note.summary":"The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for exactly this call, once.","approvals.title.system":"A system action","approvals.note.system":"It acts on Home Assistant as a whole and cannot be undone: ha-airlock keeps no record of the state before it, and the page has no undo for it.","clients.done.approved":"Approved with the profile {profile}. The application continues on its own.","clients.done.denied":"Denied. The application is told so.","clients.done.revoked":"Access revoked. The application has no access any more.","clients.waiting.heading":"Waiting for your approval","clients.waiting.empty":"No application is waiting.","clients.label.identified_by":"Identified by","clients.label.answer_to":"Answer goes to","clients.loopback":"— an address on the computer running the application. Any program on that computer can claim to be this application.","clients.note.approve_only":"Approve only if you started this yourself just now and the code above is the one your browser shows.","clients.profile.choose":"choose …","clients.note.remote":"An application of the profile remote reads and controls only what a rule naming it or the profile remote opens. Whatever a rule says, it never changes configuration, starts a system action or reads Home Assistant's files, raw logs or the diagnoses whose text can name where someone is; it never reads an entity that tells where someone is, never controls a lock, an alarm panel, a garage, door or gate cover, a gas valve, a setting or a button of a device that holds one or a text in password mode, and its results lose the attributes that tell where someone is.","clients.unopened":"No rule names this application or the profile remote: every call it makes is refused.","clients.approved.heading":"Approved","clients.approved.empty":"No application is approved.","clients.label.approved":"Approved","clients.label.last_used":"Last used","clients.revoke.confirm":"Revoke this access? The application loses its access at once.","clients.button.revoke":"Revoke","clients.button.revoke_access":"Revoke access","rules.summary":"{name}: {classes} – {effect}, for {whom}","rules.summary.off":"{summary}, switched off","rules.whom.client":"application {client}","rules.whom.clients":"applications {client}","rules.whom.profile":"profile {profile}","rules.whom.profiles":"profiles {profile}","rules.whom.every":"every local application","rules.done.applied.one":"Applied: {count} rule is in force, recorded in the audit log.","rules.done.applied.other":"Applied: {count} rules are in force, recorded in the audit log.","rules.done.accepted":"Accepted: the stored rules are in force again, and your acceptance is recorded.","rules.done.reset":'Reset: the only rule is "{name}", and the reset is recorded.',"rules.preset.not_json":"The rules as text are not JSON; correct them before adding a preset.","rules.preset.no_list":"The rules as text hold no list of rules; correct them before adding a preset.","rules.preset.added":'"{name}" is added to your changes. Check them to see what they change, then apply them.',"rules.broken.title":"Every tool call is refused.","rules.broken.acceptable":"Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.","rules.button.accept":"Accept these rules","rules.button.accept_confirm":"Press again to accept: these rules decide every call","rules.broken.unusable":"The stored file cannot be used, so it cannot be accepted. It reads:","rules.button.reset":'Reset to "{name}"',"rules.button.reset_confirm":'Press again to reset: only "{name}" stays',"rules.in_force.one":"{count} rule is in force. It decides every tool call; a call it does not match is refused, and a list leaves out what it does not allow. A configuration change always needs your approval, of the call itself or by a work session.","rules.in_force.other":"{count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always needs your approval, of the call itself or by a work session.","rules.label.draft":"Rules as text (JSON)","rules.button.check":"Check","rules.button.apply":"Apply","rules.button.apply_confirm":"Press again to apply: this loosens the rules","rules.button.discard":"Discard changes","rules.button.reread":"Read the rules again","rules.note.apply":"Apply is offered once the changes are checked, and only for what was checked. Checksum of the rules in force:","rules.invalid":"The changes cannot be applied: {error}","rules.checked.heading":"What applying changes","rules.checked.edited":"The rules were edited after the check. Check them again.","rules.checked.stale":"The rules in force changed since this page read them. Discard your changes or copy them, and start from the rules in force.","rules.checked.loosens":"These changes loosen the rules: they let calls run that are refused or wait now.","rules.checked.none":"No rule changes.","rules.checked.added":"Added:","rules.checked.removed":"Removed:","rules.checked.changed":"Changed:","rules.checked.line_loosens":"— loosens","rules.effects.unread":"What they change for each entity could not be read: Home Assistant could not be read: {reason}. The rules above are compared all the same.","rules.effects.none":"For the approved applications, no entity is decided otherwise.","rules.effects.some":"For the approved applications, these entities are decided otherwise:","rules.effects.column.class":"Type of access","rules.effects.column.from":"From","rules.effects.column.to":"To","rules.effects.column.entities":"Entities","rules.effects.more":"{count}: {examples} and {more} more","rules.effects.note":"Tools that name no entity are compared by the rules above only.","rules.written.some":"What ha-airlock wrote that these changes decide otherwise:","rules.written.none":"Nothing ha-airlock wrote is decided otherwise by these changes.","rules.written.unread":"What ha-airlock wrote could not be decided under these changes: Home Assistant could not be read: {reason}. Whether they decide it otherwise is not known.","rules.written.state.allowed":"allowed","rules.written.state.flagged":"no longer allowed","rules.written.state.undecided":"not decided","rules.written.undecided":"could not be decided: {reason}","rules.written.rules":"rules: {rules}","rules.presets.heading":"Presets","rules.presets.note":"A preset is added to your changes; check and apply them to put it in force.","rules.presets.add":"Add","rules.mode.label":"How the rules are edited","rules.mode.form":"Form","rules.mode.text":"Text","rules.button.new":"New rule","rules.bar.label":"Changes not applied","rules.bar.draft":"not applied","rules.bar.none":"No pending changes.","rules.bar.text_only":"The rules as text are not a rule set the form can read; check them to see why.","rules.bar.summary.one":"{count} rule added or changed, {removed} removed","rules.bar.summary.other":"{count} rules added or changed, {removed} removed","rules.filter.search":"Search: name, id, area, label …","rules.filter.effect":"Effect","rules.filter.effect_all":"Every effect","rules.filter.class":"Type of access","rules.filter.class_all":"Every type of access","rules.filter.changed":"Only what is not applied","rules.filter.count.one":"{shown} of {count} rule","rules.filter.count.other":"{shown} of {count} rules","rules.column.on":"On","rules.column.rule":"Rule","rules.column.selects":"Applies to","rules.column.classes":"Types of access","rules.column.effect":"Effect","rules.column.except":"except {except}","rules.mark.added":"new","rules.mark.changed":"changed","rules.form.none":"Choose a rule in the table, or add a new one.","rules.form.malformed":"This rule cannot be edited in the form: {fields} do not have the shape of a rule. Edit it as text; the check says what is wrong.","rules.form.unreadable":"The form cannot read the rules ({error}); edit them as text.","rules.form.new_name":"New rule","rules.form.name":"Name","rules.form.id":"Id:","rules.form.enabled":"Switched on","rules.form.whom":"For","rules.form.whom.every":"Every local application","rules.form.whom.profile":"Profiles","rules.form.whom.client":"Applications","rules.form.whom.remote_grant":"(also its remote grant)","rules.form.subject":"Applies to (any condition is enough)","rules.form.except":"Except","rules.form.all":"everything","rules.form.add_condition":"+ Condition","rules.form.add_exception":"+ Exception","rules.form.classes":"Types of access","rules.form.remote_closed":"The profile remote is never given a change of configuration, a system action or a read of files: for those types of access this rule decides nothing.","rules.form.effect":"Effect","rules.form.effect_refused":"* A chosen type of access does not take this effect; the check will refuse the changes.","rules.form.whole_refused":'* A chosen type of access is a system action: it has no subject to select. The rule must apply to "everything" with no exception, or the check will refuse the changes.',"rules.form.remove_rule":"Delete rule","rules.form.remove_confirm":'Press again to delete – takes effect after "Apply"',"rules.form.search":"Search by name or id; Enter takes an id as typed","rules.form.count.one":"{count} entity","rules.form.count.other":"{count} entities","rules.form.series.one":"{count} statistic","rules.form.series.other":"{count} statistics","rules.form.unknown":"unknown to Home Assistant","rules.form.remove":"Remove {id}","rules.form.list.entities":"Entities","rules.form.list.domains":"Domains","rules.form.list.devices":"Devices","rules.form.list.areas":"Areas","rules.form.list.floors":"Floors","rules.form.list.labels":"Labels","rules.form.list.device_classes":"Device classes","rules.form.list.integrations":"Integrations","rules.form.list.entity_categories":"Entity categories","rules.form.list.statistics":"External statistics","in_force.no_client":"No application is approved yet, so no rules apply to one.","in_force.label.domain":"Domain","in_force.loading":"Loading …","in_force.label.list_tools":"List tools","in_force.no_entity":"No entity matches.","in_force.label.in_registry":"In registry","in_force.yes":"yes","in_force.no":"no","in_force.label.devices":"Devices","in_force.label.floor":"Floor","in_force.label.labels":"Labels","in_force.label.device_class":"Device class","in_force.label.integration":"Integration","in_force.label.entity_category":"Entity category","in_force.no_rule":"No rule matches.","what_if.no_client":"No application is approved yet, so no call can be tested.","what_if.intro":"What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now. Nothing runs, nothing is asked for and nothing is recorded.","what_if.label.arguments":"Arguments (JSON)","what_if.button.foresee":"Test","what_if.not_json":"The arguments are not JSON.","what_if.asking":"Asking …","what_if.outcome.refused":"Refused before it runs.","what_if.outcome.filtered":"Runs; the filter then decides each item, so the rules above say only that the list runs.","what_if.outcome.approval":"Waits for your approval on this page.","what_if.outcome.runs":"Runs.","what_if.label.kill_switch":"Halted","what_if.halted":"Yes: the call is refused for that alone. Below is what it meets once tool calls run again.","what_if.label.decision":"Decision","what_if.label.outcome":"Outcome","what_if.label.record":"Record","what_if.label.changes":"Changes","common.error.detail":"{message} Cause: {detail}","error.request.too_large":"The request is too large.","error.request.shape":"The page sent an incomplete request. Reload it.","error.request.not_json":"The request must be JSON.","error.request.not_administrator":"Only a Home Assistant administrator can manage ha-airlock.","error.request.page_out_of_date":"The page is out of date. Open ha-airlock again.","error.answer_not_encoded":"The answer could not be encoded.","error.home_assistant_unread":"Home Assistant could not be read.","error.audit.record_number":"That is not a record number.","error.audit.unread":"The audit log could not be read.","error.audit.remove_unnamed":"The page sent an incomplete request. Reload it.","error.audit.not_removable":"No closed file of the audit log ends with that record. Reload the page.","error.audit.backup":"Nothing was removed: a backup is under way. Try again when it has ended; if none is, restart the App.","error.audit.removal_pending":"Nothing was removed: a removal of more files is on record and not ended. Remove up to that record or further, or restart the App when no backup is under way.","error.audit.not_removed":"The files were not removed, or not all of them. Check the App's log; if the audit log has a record of the removal, the next start with no backup under way ends it.","error.audit.failed":"The audit log takes no more records after a failed write, so ha-airlock refuses every write until it is restarted. Restart ha-airlock; the cause that follows says what became of this one.","error.audit.announcements":"The list does not know that choice for the announced records.","error.page.limit":"That is not a number of entries per page.","error.changes.unnamed":"The page sent an incomplete request. Reload it.","error.changes.cursor":"That change does not exist (any more).","error.list.cursor":"The list no longer holds the item this page started after.","error.changes.unknown":"That change does not exist (any more).","error.changes.undone":"Not undone: the change was undone already.","error.changes.not_made":"Not undone: the change was not made; there is nothing to undo.","error.changes.not_undoable":"Not undone: this change cannot be undone by this server.","error.changes.changed_since":"Not undone: the object has changed since.","error.changes.rule_label":"Not undone: the object is a label the owner's rules name, which ha-airlock does not change.","error.changes.unchecked":"Not undone: the object could not be read from Home Assistant.","error.changes.in_use":"Not undone: the object is still in use.","error.changes.gone":"Not undone: Home Assistant does not find the object any more.","error.changes.expired":"Not undone: Home Assistant no longer keeps what belonged to the deleted object.","error.changes.rules_unread":"Not undone: the owner's rules cannot be read, so no label is changed back.","error.changes.failed":"The undo reported a problem.","error.changes.forgotten":"Not undone: the object was forgotten.","error.changes.busy":"Nothing done: another undo or forget is still running. Try again shortly.","error.changes.not_announced":"Not undone: the undo could not be recorded in the audit log first, so nothing was changed.","error.forget.forgotten":"Not forgotten: the object was forgotten already.","error.forget.undone":"Not forgotten: the change was undone.","error.forget.not_forgettable":"Not forgotten: only the newest change of a scene, script or automation that stands can be forgotten.","error.forget.not_gone":"Not forgotten: Home Assistant still holds the object.","error.forget.unchecked":"Not forgotten: the object could not be read from Home Assistant.","error.forget.writing":"Not forgotten: a write of the object is still running.","error.forget.failed":"Forgetting reported a problem.","error.forget.not_announced":"Not forgotten: forgetting the object could not be recorded in the audit log first, so nothing was changed.","error.opened.unnamed":"The page sent an incomplete request. Reload it.","error.opened.not_as_shown":"Nothing acknowledged: an entity changed again, or is no longer waiting. Look at the list again.","error.opened.unrecorded":"Nothing acknowledged: it could not be recorded or stored. Check the App's log.","error.decision_unrecorded":"The decision could not be recorded and did not take effect.","error.approvals.unnamed":"The page sent an incomplete request. Reload it.","error.approvals.gone":"That call has expired or was already decided.","error.clients.unnamed":"The page sent an incomplete request. Reload it.","error.clients.profile":"Choose the profile the application is approved with.","error.clients.gone":"That request has expired or was already decided.","error.clients.grant_unnamed":"The page sent an incomplete request. Reload it.","error.clients.grant_gone":"That application is not approved any more.","error.clients.revoke_unsaved":"Access ended now, but that could not be recorded or saved. If ha-airlock restarts before it can write again, the application may get its access back: check the App's log, and look at this list after a restart.","error.in_force.client_unnamed":"The page sent an incomplete request. Reload it.","error.in_force.client_unknown":"No approved application has that id.","error.in_force.client_profiles":"The application holds grants of different profiles; choose one of them.","error.in_force.entity_shape":"That is not an entity id.","error.in_force.entity_unknown":"Home Assistant does not know that entity.","error.names.kind":"The page sent an incomplete request. Reload it.","error.in_force.class":"The page sent an incomplete request. Reload it.","error.in_force.group":"The page sent an incomplete request. Reload it.","error.rules.not_in_force":"ha-airlock refuses every call: its rules are not the ones last recorded.","error.rules.too_long":"The rules are longer than {limit} bytes.","error.rules.stale_draft":"Nothing changed: the rules changed since they were shown. Check your changes again.","error.rules.stale":"Nothing changed: the rules changed since they were shown. Look at them again.","error.rules.invalid":"Nothing changed: the rules are not valid.","error.rules.not_checked":"Nothing changed: the changes were not checked against the rules in force. Check them again.","error.rules.loosen":"Nothing changed: the changes loosen the rules. Check them and look at what they open first.","error.rules.shown_unnamed":"The page sent an incomplete request. Reload it.","error.rules.in_order":"Nothing changed: the stored rules are in order.","error.rules.broken":"Nothing changed: the stored rules are not the ones last recorded.","error.rules.failed":"The rules reported a problem.","error.restore.unnamed":"The page sent an incomplete request. Reload it.","error.restore.not_pending":"That restore was already acknowledged, or another came after it. Reload the page.","error.restore.unrecorded":"Not acknowledged: it could not be recorded. Check the App's log.","app.restored.text":"ha-airlock's data came from a backup ({time}). The access of every application was ended: approve again those you still use. The rules, the audit log and whether tool calls are halted are the backup's; check the rules. This also shows once after an update from a version before 0.112.0.","app.restored.log_begun":"ha-airlock's audit log was moved aside or removed, and a new one was begun ({time}). Which applications had been revoked was known only to the old log, so the access of every application was ended: approve again those you still use. Every tool call is refused until you accept or reset the rules, and the recorded history of entities from before this time is no longer given out.","app.restored.acknowledge":"I have checked it","error.halt.unnamed":"The page sent an incomplete request. Reload it.","error.halt.engaged_unrecorded":"Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.","error.halt.release_unrecorded":"Still halted: the release could not be recorded or stored. Check the App's log, then release again.","error.halt.press_unrecorded":"Not halted, but the press could not be recorded or stored. Check the App's log.","error.preferences.language_unknown":"Choose English, German or the browser's language.","error.preferences.none":"The page sent an incomplete request. Reload it.","error.preferences.appearance_unknown":"Choose light, dark or the browser's setting.","error.preferences.unstored":"The choice could not be stored. Check the App's log.","error.filters.view":"The page sent an incomplete request. Reload it.","error.filters.name":"A saved filter needs a name of at most 64 characters.","error.filters.query":"The filter is too long, or not a list's query.","error.filters.too_many":"A list keeps at most 20 saved filters. Remove one first.","error.filters.unknown":"There is no saved filter of that name.","error.session.unnamed":"The page sent an incomplete request. Reload it.","error.session.invalid":"No work session was opened: tick what it covers, and stay within the numbers offered.","error.session.open":"No work session was opened: one is open already.","error.session.unreviewed":"No work session was opened: look at what the last one changed and acknowledge it first.","error.session.halted":"No work session is open: ha-airlock is halted. Release it first.","error.session.rules":"No work session is open: the rules are not in order, or were changed just now.","error.session.client":"No work session is open: the application is not approved with the profile local.","error.session.unrecorded":"No work session was opened: it could not be recorded. Check the App's log.","error.session.gone":"That work session has ended already.","error.session.end_unrecorded":"The work session has ended, but that could not be recorded. Check the App's log.","error.session.not_pending":"That work session does not wait to be acknowledged. Reload the page.","error.session.review_unrecorded":"Not acknowledged: it could not be recorded. Check the App's log.","error.what_if.shape":"The page sent an incomplete request. Reload it.","error.what_if.tool_unnamed":"The page sent an incomplete request. Reload it.","error.what_if.arguments_not_object":"The arguments must be a JSON object.","notice.not_confined":"ha-airlock runs without its AppArmor profile in force (the kernel says: {label}). The profile is what keeps the server, should it be taken over, from writing outside its data folder and from executing programs. Check that AppArmor is enabled on the host and that the App's protection mode is on.","notice.policy_file":"The policy file {path} is no longer read: the rules on this page decide what an application may do. Remove the file once your rules are set.","stop.unauthenticated":"the caller is not authenticated","stop.halted":"ha-airlock is halted","stop.rate_limited":"the application sent too many calls","stop.rules_broken":"the rules are not the ones last recorded","stop.unknown_tool":"there is no such tool","stop.undeclared_change":"the tool does not declare what it changes","stop.restored_entry":"Home Assistant gave the creation what it kept of a deleted object, or it could not be read back","stop.undeclared_action":"the tool does not declare what it does","stop.remote_profile":"open only to an application approved with the profile local","stop.undeclared_endpoint":"the tool tried to send Home Assistant a request it does not declare","stop.undeclared_subjects":"the tool does not declare what it is about","stop.own_app_unknown":"the App's own entities cannot be told apart","stop.own_app":"the entity belongs to ha-airlock's own App","stop.forwards":"the entity acts on other entities when it is controlled","stop.hassio_entity":"the entity belongs to the hassio integration, which starts and stops Apps","stop.lineage_unknown":"no record of removed entities is kept, so a removed entity's history cannot be told apart from this one's","stop.unregistered":"the entity has no entry in Home Assistant's entity registry, so what it acts on cannot be read","stop.invalid_arguments":"the arguments are not valid","stop.unresolved":"the subjects could not be read","stop.shape_mismatch":"the result does not have the declared shape","stop.filtered":"the rules left items of the list out","stop.too_large":"the change is too large to put before the owner","stop.rule_label":"the change touches a label the owner's rules name, or such a label cannot be checked","stop.content_unchecked":"ha-airlock cannot read what this configuration would do","stop.never_service":"it calls a service ha-airlock never calls, whatever the rules say","stop.content_refused":"the configuration holds something ha-airlock does not write","stop.presence":"the entity tells where someone is: open only to an application approved with the profile local","stop.secret_state":"the entity is a text in password mode, or not known to be in text mode: its state, a password, is read by no application","stop.lock_minimum":"the configuration names a lock, an alarm panel, a garage, door or gate cover, a gas valve, a setting or a button of a device that holds one, or a text in password mode","stop.unsupported":"the entity does not state the feature the service needs, so Home Assistant would refuse it","stop.unknown_entity":"the configuration names an entity Home Assistant does not know","stop.undo":"an undo","stop.forget":"a forget","written.note":'Scenes, scripts, automations and dashboards ha-airlock wrote that still stand, each checked against the rules in force as writing it again would be. "No longer allowed" changes nothing in Home Assistant: what was written stays in effect until you undo or change it.',"written.empty":"ha-airlock wrote no scene, script or automation that still stands.","written.title":"{kind} {what}","written.title_named":'{kind} "{name}" ({what})',"written.state.allowed":"allowed by the rules in force","written.state.flagged":"no longer allowed: the rules in force would refuse it","written.state.undecided":"not decided","written.denied":"denied by {rules}","written.no_rule":"no rule allows it","written.at":"at {place}","written.object_unknown":"Its entity was never learned; its content was decided, the object itself was not.","written.changed_since":"Changed in Home Assistant since ha-airlock wrote it; an undo would be refused.","written.details":"As written and as it is now","written.column.written":"As written","written.column.now":"Now","written.load":"Check again","written.changed_since_fields":"Changed in Home Assistant since ha-airlock wrote it (fields: {fields}); an undo would be refused.","written.flagged_count":"{count} no longer allowed","opened.note":"Entities a change in Home Assistant (a new entity, a move into an area, a label) opened to an application under the rules in force; acknowledge each once you have looked at it.","opened.load":"Read again","opened.acknowledge":"Acknowledge","opened.acknowledge_all":"Acknowledge all shown","opened.done":"Acknowledged: {count}.","opened.new":"new","opened.rules":"rules: {rules}","opened.empty":"No change in Home Assistant opened anything.","opened.empty_since":"No change in Home Assistant opened anything since","opened.since":"since","opened.state.title":"Home Assistant's registries are not being watched","opened.state.starting":"Not yet read: what a change in Home Assistant opened is not known yet.","opened.state.behind":"The connection to Home Assistant is lost; a change may have gone unseen","opened.state.unreadable":"Home Assistant's registries cannot be read; a change may have gone unseen.","stop.client_unknown":"the application that wrote it is no longer approved","label.named":'"{name}"',"label.effect.allow":"Allow","label.effect.ask":"Ask first","label.effect.deny":"Deny","label.class.read":"Read","label.class.control":"Control","label.class.diagnose":"Diagnose","label.class.files":"Read configuration files","label.class.configure":"Change {kinds}","label.class.system:backup":"Start a backup","label.class.system:restart":"Restart Home Assistant Core","label.class.system:app":"Start, stop or restart an App","label.class.system:update":"Install an App's or Core's update","label.kind.helper":"Helper","label.kind.area":"Area","label.kind.label":"Label","label.kind.entity":"Entity","label.kind.scene":"Scene","label.kind.script":"Script","label.kind.automation":"Automation","label.kind.dashboard":"Dashboard","label.kinds.helper":"helpers","label.kinds.area":"areas","label.kinds.label":"labels","label.kinds.entity":"entities","label.kinds.scene":"scenes","label.kinds.script":"scripts","label.kinds.automation":"automations","label.kinds.dashboard":"dashboards","label.event.tool_call":"Tool call","label.event.client_approved":"Application approved","label.event.client_denied":"Application denied","label.event.action_approved":"Call approved","label.event.action_denied":"Call denied","label.event.action_expired":"Approval expired","label.event.kill_switch":"Halt","label.event.grant_revoked":"Access revoked","label.event.registry_opened":"Opened by a change in Home Assistant","label.event.registry_acknowledged":"Opening acknowledged","label.event.registry_baseline":"Registry baseline taken","label.event.rules":"Rules","label.event.segment_closed":"File of the audit log closed","label.event.segment_opened":"Next file of the audit log","label.event.carried":"Record carried over","label.event.segments_missing":"Files of the audit log missing","label.event.segments_removed":"Files of the audit log removed","label.event.change_undone":"Change undone","label.event.change_not_undone":"Change not undone","label.event.change_forgotten":"Object forgotten","label.event.change_not_forgotten":"Object not forgotten","label.event.change_undo_failed":"Undo failed","label.event.provisioning":"Creation of own user","label.event.outcome_unknown":"Outcome not known","label.event.data_restored":"Data restored, or audit log begun anew","label.announced.tool_call":"Tool call announced","label.announced.change_undone":"Undo announced","label.announced.change_forgotten":"Forgetting announced","label.announced.provisioning":"Creation of own user announced","label.announced_as":"Announced: {event}","label.decision.denied":"denied","label.decision.approved":"approved","label.decision.expired":"expired","label.decision.engaged":"halted","label.decision.released":"resumed","label.decision.filtered":"filtered","label.decision.undo":"undone","label.decision.forget":"forgotten","label.decision.bootstrap":"first start","label.decision.created":"created","label.decision.applied":"applied","label.decision.accepted":"accepted","label.decision.reset":"reset","label.decision.profile":"profile {profile}","preset.read-everything.name":"Read everything","preset.read-everything.description":"Every application of the profile local reads every entity and diagnoses the system. Denying the reading of an entity does not remove its name from the free text of a diagnosis.","preset.control-lights-and-switches.name":"Control lights and switches","preset.control-lights-and-switches.description":"Every application of the profile local switches every light and every switch, without asking.","preset.configure-helpers.name":"Configure helpers","preset.configure-helpers.description":"Every application of the profile local may propose a change to a helper; each one needs your approval.","session.title":"Work session","session.about":"In a work session one application does what you tick here without asking you each time. The rules still decide every call, everything is recorded, and afterwards you see what was done and can undo the changes.","session.choose":"Choose an application","session.no_client":"No application is approved with the profile local, so there is none to open a work session for.","session.scope.registries":"Helpers, areas, labels and names","session.scope.registries.about":"Create and change them; delete only what the work session created.","session.scope.dashboards":"Dashboards","session.scope.dashboards.about":"Create and change them; delete only what the work session created.","session.scope.acting":"Scenes, scripts and automations","session.scope.acting.about":"Create them; change and delete what the work session created. They go on working after it ends. Running them still waits for you.","session.scope.existing":"Existing scenes, scripts and automations too","session.scope.existing.about":"Change and delete those that were there before. An application that was misled can take the point out of an automation that protects your home, and you see it only in the review.","session.scope.backup":"One backup","session.scope.backup.about":"Create a backup with the settings stored in Home Assistant, once.","session.scope.control":"Switching what your rules ask about","session.scope.control.about":"Control an entity directly without asking you. It takes effect at once and cannot be undone.","session.scope.apps.one":"Start, stop and restart Apps: {count} chosen","session.scope.apps.other":"Start, stop and restart Apps: {count} chosen","session.scope.apps.about":"At most 10 times, only the Apps ticked here. It cannot be undone.","session.scope.apps_named":"Start and stop of {apps}","session.no_apps":"Home Assistant names no App.","session.still_asks":"These still wait for you: locks, alarm panels and the like; updates and a restart of Home Assistant; running scenes, scripts and automations; a script or an automation that sends a message or uses an entity your rules ask about; deleting any other thing that was there before; and any change that could alter what your rules decide.","session.label.minutes":"Minutes (at most {max})","session.label.writes":"Calls (at most {max})","session.label.scope":"Covers","session.label.opened":"Opened","session.label.until":"Ends at the latest","session.label.ended":"Ended","session.label.used":"Calls","session.label.refused":"Calls refused","session.used_of":"{used} of {writes}","session.idle.one":"or in {count} minute without another call","session.idle.other":"or in {count} minutes without another call","session.changes":"What it did so far, newest first:","session.no_changes":"Nothing was done.","session.label.automations":"New automations (at most {max})","session.label.existing":"Existing ones changed or deleted (at most {max})","session.used.automations":"{used} of {max} new automations","session.used.existing":"{used} of {max} existing ones","session.made.acting":"What acts by itself: scenes, scripts and automations","session.made.quiet":"Everything else that was changed","session.made.acts":"What cannot be undone","session.act.done":"Done","session.act.open":"Not finished yet, or its outcome is not known","session.button.open":"Open work session","session.button.end":"End now","session.button.acknowledge":"I have looked at it","session.button.undo":"Undo everything","session.button.undo_confirm":"Yes, undo everything","session.button.busy":"Working …","session.undo_confirm":"Every change of this work session is undone, newest first. What was changed since then stays as it is, and so does what cannot be undone.","session.undone.one":"{count} change undone.","session.undone.other":"{count} changes undone.","session.undone_differs.one":"For {count} of them Home Assistant did not give everything back; the audit log says what.","session.undone_differs.other":"For {count} of them Home Assistant did not give everything back; the audit log says what.","session.undone_left.one":"{count} was not undone; undo it by itself to see why.","session.undone_left.other":"{count} were not undone; undo one by itself to see why.","session.acknowledged":"Done. You can open another work session.","session.review.about":"This work session has ended. Look at what it did; you can undo each change or all of them. Another one opens only after you have acknowledged this one.","session.bar.title":"A work session is open","session.bar":"{application}: {scope}. Minutes left: {minutes}, calls left: {writes}.","session.bar.link":"Show","session.bar.review":"A work session has ended and waits for you to look at what it changed.","session.reason.time":"The time was up.","session.reason.idle":"Nothing was done for too long.","session.reason.clock":"The clock was set back.","session.reason.administrator":"An administrator ended it.","session.reason.denied":"An administrator denied a call of the application.","session.reason.refused":"Too many calls of the application were refused.","session.reason.kill_switch":"ha-airlock was halted.","session.reason.rules":"The rules were changed.","session.reason.revoked":"The access of the application was revoked.","session.reason.profile":"The application was given another profile.","session.reason.restart":"ha-airlock was restarted.","label.event.session_opened":"Work session opened","label.event.session_ended":"Work session ended","label.event.session_reviewed":"Work session acknowledged","audit.label.session":"Work session","changes.in_session":"in a work session","what_if.outcome.in_session":"Runs: the open work session covers it."};function ht(n,e){return e===void 0?n:n.replace(/\{(\w+)\}/g,(t,s)=>Object.hasOwn(e,s)?String(e[s]):t)}function pn(n,e,t,s,a){let l=new Intl.PluralRules(e).select(s),d=n[`${t}.${l}`]??n[`${t}.other`]??t;return ht(d,{count:s,...a})}var pt=(document.documentElement.lang||"").toLowerCase().split("-")[0]==="de"?"de":"en",gn=pt==="de"?hn:ut;function P(n){return Object.hasOwn(ut,n)}function r(n,e){return ht(gn[n],e)}function k(n,e,t){return pn(gn,pt,n,e,t)}var Ir=new Intl.DateTimeFormat(pt,{dateStyle:"medium",timeStyle:"medium"});function $(n){let e=new Date(n);return n===""||Number.isNaN(e.getTime())?n:Ir.format(e)}function x(n){return n===""?"":n.replace("T"," ").replace(/(\.\d+)?Z$/,"")+" UTC"}var Ur=document.querySelector('meta[name="airlock-token"]'),fn=Ur?.content??"";function mn(n){return P(n.key)?r(n.key,n.params):n.key}function ze(n){let e=`stop.${n}`;return P(e)?r(e):n}function Br(n){if(typeof n.key=="string"&&P(n.key)){let e=typeof n.params=="object"&&n.params!==null?n.params:void 0,t=r(n.key,e);return typeof n.detail=="string"&&n.detail!==""?r("common.error.detail",{message:t,detail:n.detail}):t}return typeof n.error=="string"&&n.error!==""?n.error:void 0}var he=class extends Error{status;constructor(e,t){super(t),this.status=e}};function A(n){return bn(n,{headers:{"X-Airlock-Token":fn,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function S(n,e){return bn(n,{method:"POST",headers:{"X-Airlock-Token":fn,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function bn(n,e){let t=await fetch(n,e);if(!t.ok){let s=r("common.error.status",{status:t.status});try{s=Br(await t.json())??s}catch{}throw new he(t.status,s)}return await t.json()}var vn=()=>A("api/v1/status");function Ne(n,e){let t=e?.toString()??"";return t?`${n}?${t}`:n}var gt=["read","control","configure:entity","configure:helper","configure:scene","configure:script","configure:automation"],J=()=>A("api/v1/clients");async function De(){let n=await J(),e=[];for(let t of n.clients??[])e.some(s=>s.id===t.id&&s.profile===t.profile)||e.push(t);return e.sort((t,s)=>t.id===s.id?t.profile.localeCompare(s.profile):t.id<s.id?-1:1),{clients:e}}var wn=()=>A("api/v1/clients/waiting");function kn(n,e,t){return S("api/v1/clients/decide",{code:n,approve:e,profile:t})}function yn(n){return S("api/v1/restore/acknowledge",{record:n})}function $n(n){return S("api/v1/halt",{engage:n})}var _n=()=>A("api/v1/session");function xn(n,e,t){return S("api/v1/session/open",{client:n,scope:e,numbers:t})}var An=()=>A("api/v1/session/apps"),Sn=n=>A(`api/v1/session/acts?${new URLSearchParams({session:n}).toString()}`);function pe(n,e){return S(`api/v1/session/${n}`,{session:e})}function En(n){return S("api/v1/session/undo",{session:n})}var Rn=()=>A("api/v1/preferences");function ft(n){return S("api/v1/preferences",n)}function Tn(n){return S("api/v1/clients/revoke",{grant:n})}var Cn=n=>A(Ne("api/v1/in-force",n));function Ln(n,e,t){let s=new URLSearchParams({entity:n,client:e,profile:t});return A(`api/v1/explain?${s.toString()}`)}var Pn=()=>A("api/v1/tools");function zn(n,e,t,s){return S("api/v1/what-if",{client:n,profile:e,tool:t,arguments:s})}function Nn(n){return S("api/v1/audit/remove",{through:n})}var ge=n=>A(Ne("api/v1/audit",n)),mt=n=>A(Ne("api/v1/changes",n));function He(n){return S("api/v1/changes/undo",{id:n})}function Dn(n){return S("api/v1/changes/forget",{id:n})}var Y=n=>A(Ne("api/v1/written",n)),Hn=()=>A("api/v1/opened");function jn(n){return S("api/v1/opened/acknowledge",{items:n})}var On=()=>A("api/v1/filters");function qn(n,e,t){return S("api/v1/filters",{view:n,name:e,query:t})}function Mn(n,e){return S("api/v1/filters/delete",{view:n,name:e})}var X=()=>A("api/v1/approvals");function Fn(n,e){return S("api/v1/approvals/decide",{id:n,approve:e})}var ee=()=>A("api/v1/rules");function Wn(n,e){return S("api/v1/rules/check",{base:n,rules:e})}function In(n,e,t){return S("api/v1/rules",{base:n,rules:e,shown:t})}function Un(n){return S("api/v1/rules/accept",{shown:n})}function Bn(){return S("api/v1/rules/reset",{})}var Vn=()=>A("api/v1/presets");var Vr={info:"M11,9H13V7H11M12,20C7.59,20 4,16.41 4,12C4,7.59 7.59,4 12,4C16.41,4 20,7.59 20,12C20,16.41 16.41,20 12,20M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M11,17H13V11H11V17Z",warning:"M12,2L1,21H23M12,6L19.53,19H4.47M11,10V14H13V10M11,16V18H13V16",error:"M11,15H13V17H11V15M11,7H13V13H11V7M12,2C6.47,2 2,6.5 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20Z",success:"M20,12A8,8 0 0,1 12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4C12.76,4 13.5,4.11 14.2,4.31L15.77,2.74C14.61,2.26 13.34,2 12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12M7.91,10.08L6.5,11.5L11,16L21,6L19.59,4.58L11,13.17L7.91,10.08Z"},Jn=n=>i`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path fill="currentColor" d=${Vr[n]}></path></svg>`;var y=f`
  /* ha-button.ts:59-78: 40px, pill radius, 16px inline padding, weight
     500, 14px, a 150ms background transition. */
  button {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--ha-space-2);
    min-height: 40px;
    padding: 0 var(--ha-space-4);
    border: 1px solid transparent;
    border-radius: var(--ha-border-radius-pill);
    font: inherit;
    font-size: var(--ha-font-size-m);
    font-weight: var(--ha-font-weight-medium);
    line-height: 1;
    color: var(--ha-color-on-neutral-normal);
    background-color: var(--ha-color-fill-neutral-normal-resting);
    cursor: pointer;
    transition: background-color var(--ha-animation-duration-fast) ease-out;
    -webkit-tap-highlight-color: transparent;
  }
  /* :98-105: size s, 32px with 12px padding. */
  button.s {
    min-height: 32px;
    padding: 0 var(--ha-space-3);
  }
  /* :220-246: hover, the filled disabled state. */
  @media (hover: hover) {
    button:not(:disabled):hover {
      background-color: var(--ha-color-fill-neutral-normal-hover);
    }
    button.accent:not(:disabled):hover {
      background-color: var(--airlock-accent-fill-hover);
    }
    button.danger:not(:disabled):hover {
      background-color: var(--ha-color-fill-danger-loud-hover);
    }
  }
  button:disabled {
    cursor: default;
    color: var(--ha-color-on-disabled-normal);
    background-color: var(--ha-color-fill-disabled-normal-resting);
  }
  /* :252-265: accent, white on the loud fill (the brand fill is the
     page's own, theme.ts). */
  button.accent {
    color: var(--ha-color-on-primary-loud);
    background-color: var(--airlock-accent-fill);
  }
  button.danger {
    color: var(--ha-color-on-danger-loud);
    background-color: var(--ha-color-fill-danger-loud-resting);
  }
  button.accent:disabled,
  button.danger:disabled {
    color: var(--ha-color-on-disabled-loud);
    background-color: var(--ha-color-fill-disabled-loud-resting);
  }
  /* :205-232: plain, no fill, also under the pointer. */
  button.plain {
    background-color: transparent;
  }
  button.plain:disabled {
    color: var(--ha-color-on-disabled-quiet);
    background-color: transparent;
  }

  /* input/ha-input.ts:497-506,561-570, the outlined form: 1px quiet
     border, card background, radius 8px, 8px inline padding; a normal
     border under the pointer, the primary colour with focus, the form's
     disabled fill. Its 32px is raised to the button's 40px, so a field and
     a button in one row line up. */
  input:not([type="checkbox"]):not([type="radio"]),
  select,
  textarea {
    box-sizing: border-box;
    font: inherit;
    font-size: var(--ha-font-size-m);
    color: var(--primary-text-color);
    background-color: var(--card-background-color);
    border: 1px solid var(--ha-color-border-neutral-quiet);
    border-radius: var(--ha-border-radius-md);
    transition: border-color var(--ha-animation-duration-fast) ease-in-out;
  }
  input:not([type="checkbox"]):not([type="radio"]),
  select {
    min-height: 40px;
    padding: 0 var(--ha-space-2);
  }
  textarea {
    padding: var(--ha-space-2) var(--ha-space-3);
    font-family: var(--ha-font-family-code);
    font-size: var(--ha-font-size-s);
  }
  input:not([type="checkbox"]):not([type="radio"]):hover,
  select:hover,
  textarea:hover {
    border-color: var(--ha-color-border-neutral-normal);
  }
  input:not([type="checkbox"]):not([type="radio"]):focus,
  select:focus,
  textarea:focus {
    border-color: var(--primary-color);
    outline: none;
  }
  input:disabled,
  select:disabled,
  textarea:disabled {
    color: var(--ha-color-text-disabled);
    background-color: var(--ha-color-form-background-disabled);
  }
  input[type="checkbox"]:not([role="switch"]),
  input[type="radio"] {
    accent-color: var(--primary-color);
  }

  /* ha-switch.ts:79-89,115-202,227: a 48 by 24 track, an 18px thumb; off is
     the quiet disabled fill with a neutral border and thumb, on the normal
     primary fill with a loud primary border and thumb. The thumb is drawn
     as the track's background, so the native checkbox stays the control.
     Disabled, the track is dimmed to 0.3. */
  input[type="checkbox"][role="switch"] {
    appearance: none;
    box-sizing: border-box;
    flex: none;
    width: 48px;
    height: 24px;
    margin: 0;
    border: 1px solid var(--ha-color-border-neutral-normal);
    border-radius: var(--ha-border-radius-pill);
    background-color: var(--ha-color-fill-disabled-quiet-resting);
    background-image: radial-gradient(circle, var(--ha-color-on-neutral-normal) 8.5px, transparent 9px);
    background-size: 22px 22px;
    background-repeat: no-repeat;
    background-position: left center;
    cursor: pointer;
    transition:
      background-position var(--ha-animation-duration-fast) ease-out,
      background-color var(--ha-animation-duration-fast) ease-out;
  }
  input[type="checkbox"][role="switch"]:not(:disabled):hover {
    background-color: var(--ha-color-fill-disabled-quiet-hover);
  }
  input[type="checkbox"][role="switch"]:checked {
    border-color: var(--ha-color-border-primary-loud);
    background-color: var(--ha-color-fill-primary-normal-resting);
    background-image: radial-gradient(circle, var(--ha-color-on-primary-normal) 8.5px, transparent 9px);
    background-position: right center;
  }
  input[type="checkbox"][role="switch"]:checked:not(:disabled):hover {
    background-color: var(--ha-color-fill-primary-normal-hover);
  }
  input[type="checkbox"][role="switch"]:disabled {
    cursor: default;
    opacity: 0.3;
  }

  button:focus-visible,
  input:focus-visible,
  select:focus-visible,
  textarea:focus-visible,
  a:focus-visible {
    outline: 2px solid var(--ha-color-focus);
    outline-offset: 2px;
  }

  /* ha-alert.ts:93-175: 8px padding, a 12 % tint of the type's colour,
     radius 4px, a 24px icon in the colour, a bold title. */
  .alert {
    display: flex;
    gap: var(--ha-space-2);
    align-items: flex-start;
    padding: var(--ha-space-2);
    border-radius: var(--ha-border-radius-sm);
    color: var(--primary-text-color);
    background-color: color-mix(in srgb, var(--alert-color) 12%, transparent);
    overflow-wrap: anywhere;
    line-height: normal;
    --alert-color: var(--error-color);
  }
  .alert.info {
    --alert-color: var(--info-color);
  }
  .alert.warning {
    --alert-color: var(--warning-color);
  }
  .alert.success {
    --alert-color: var(--success-color);
  }
  .alert > .icon {
    flex: none;
    width: 24px;
    height: 24px;
    color: var(--alert-color);
  }
  .alert > .body {
    flex: 1;
    min-width: 0;
    align-self: center;
  }
  .alert .title {
    font-weight: var(--ha-font-weight-bold);
  }
  .alert a {
    color: var(--primary-color);
  }

  /* ha-label.ts:75-90,122,133-138: 32px, radius 16px, 16px padding, 12px
     at weight 500, a 1px outline, no wrap; dense is 20px with radius 8px
     and 12px padding. */
  .chip {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    gap: var(--ha-space-1);
    height: 32px;
    padding: 0 var(--ha-space-4);
    border: 1px solid var(--outline-color);
    border-radius: var(--ha-border-radius-xl);
    font-size: var(--ha-font-size-s);
    font-weight: var(--ha-font-weight-medium);
    white-space: nowrap;
    color: var(--primary-text-color);
  }
  .chip.dense {
    height: 20px;
    padding: 0 var(--ha-space-3);
    border-radius: var(--ha-border-radius-md);
  }

  /* data-table/ha-data-table.ts:1647-1649,1677,1708,1956-1958: rows 52px,
     the header 56px, 14px text, the header 12px at weight 500. */
  table {
    border-collapse: collapse;
    width: 100%;
    font-size: var(--ha-font-size-m);
  }
  th,
  td {
    text-align: left;
    vertical-align: middle;
    padding: var(--ha-space-2) var(--ha-space-3);
    border-bottom: 1px solid var(--divider-color);
    overflow-wrap: anywhere;
  }
  th {
    height: 56px;
    box-sizing: border-box;
    font-size: var(--ha-font-size-s);
    font-weight: var(--ha-font-weight-medium);
    color: var(--secondary-text-color);
  }
  td {
    height: 52px;
    box-sizing: border-box;
  }
`;function g(n,e,t){return i`<div class="alert ${n}" role=${n==="error"||n==="warning"?"alert":"status"}>
    ${Jn(n)}
    <div class="body">${t?i`<div class="title">${t}</div>`:o}${e}</div>
  </div>`}function z(n,e){let t=`${n}${e}`;return P(t)?r(t):void 0}function C(n){return z("label.effect.",n)??n}var Kn="configure:";function L(n){if(n.startsWith(Kn)){let e=n.slice(Kn.length),t=z("label.kinds.",e);return t===void 0?n:r("label.class.configure",{kinds:t})}return z("label.class.",n)??n}function R(n){return z("label.kind.",n)??n}function je(n,e){return r(n==="control"&&e.startsWith("notify.")?"approvals.use.notify":`approvals.use.${n}`)}function Qn(n){return r("label.named",{name:n})}function fe(n){let e=["registries","dashboards","acting","existing","backup","control"].filter(t=>n[t]).map(t=>r(`session.scope.${t}`));return n.apps?.length&&e.push(r("session.scope.apps_named",{apps:n.apps.join(", ")})),e.join("; ")}function bt(n){return n.client_name?`${n.client_name} (${n.client})`:n.client}function Yn(n){return z("session.reason.",n)??n}function me(n){return z("label.event.",n)??n}var Zn="outcome_unknown";function Oe(n){return n.phase==="intent"?z("label.announced.",n.event)??r("label.announced_as",{event:n.event}):me(n.event)}function qe(n){return n.phase==="intent"?n.pair===void 0?"open":n.pair.event===Zn?"unknown":"announced":n.event===Zn?"unknown":n.intent===void 0?"alone":"outcome"}var Gn="profile ";function te(n){return n.startsWith(Gn)?r("label.decision.profile",{profile:n.slice(Gn.length)}):z("label.effect.",n)??z("label.decision.",n)??z("stop.",n)??n}function Xn(n){let e=Object.entries(n.omitted_by??{}).sort(([s],[a])=>s.localeCompare(a));return e.length===0?"":` (${e.map(([s,a])=>{let l=`audit.omitted_by.${s}`;return P(l)?r(l,{count:a}):`${a} ${s}`}).join(", ")})`}var vt=f`
  .effect.allow {
    background: color-mix(in srgb, var(--success-color) 20%, transparent);
  }
  .effect.ask {
    background: color-mix(in srgb, var(--warning-color) 20%, transparent);
  }
  .effect.deny {
    background: color-mix(in srgb, var(--error-color) 20%, transparent);
  }
  .draft {
    background: color-mix(in srgb, var(--warning-color) 20%, transparent);
  }
`;function be(n){return i`<span class="chip dense effect ${n==="allow"||n==="ask"||n==="deny"?n:""}">${C(n)}</span>`}var Me=f`
  ${vt}
  .marker {
    display: inline-block;
    margin-left: var(--ha-space-1);
    padding: 0 var(--ha-space-1);
    border: 1px solid var(--divider-color);
    border-radius: var(--ha-border-radius-sm);
    color: var(--secondary-text-color);
  }
  .rules {
    display: block;
    color: var(--secondary-text-color);
  }
`;function ne(n){let e=n.rules??[];return i`${n.effect?be(n.effect):o}${n.no_match?i`<span class="marker">${r("cell.no_rule")}</span>`:o}${n.raised?i`<span class="marker">${r("cell.raised")}</span>`:o}${n.by_content?i`<span class="marker">${r("cell.by_content")}</span>`:o}
    ${n.stop?i`<span class="rules">${r("cell.stop",{stop:ze(n.stop)})}</span>`:e.length>0?i`<span class="rules">${e.join(", ")}</span>`:o}`}var Fe=f`
  .confirm {
    color: var(--error-color);
    margin: var(--ha-space-2) 0;
  }
`;function We(n){if(n.confirm!==n.id)return i`<button ?disabled=${n.busy!==""} @click=${n.press}>
      ${n.busy===n.id?r("changes.button.undoing"):r("changes.button.undo")}
    </button>`;let e=n.creation?r("changes.undo.deletes",{what:n.what}):n.empties?r("changes.undo.empties",{what:n.what}):r("changes.undo.restores",{what:n.what});return i`<p class="confirm" role="alert">${e}</p>
    <button class="danger" ?disabled=${n.busy!==""} @click=${n.press}>${r("changes.button.undo_confirm")}</button>
    <button class="plain" @click=${n.cancel}>${r("common.cancel")}</button>`}function Ie(n,e,t){return t?`${R(n)} ${Qn(t)}`:e?`${R(n)} ${e}`:R(n)}function er(n){let e=n.object??"",t=n.name_before??"",s=n.name_after??"",a=R(n.kind),l=`${a}${e?` ${e}`:""}`;if(n.creation)return e&&s?r("changes.title.created_named",{kind:a,name:s,object:e}):r("changes.title.created",{what:l});if(n.deletion)return e&&t?r("changes.title.deleted_named",{kind:a,name:t,object:e}):r("changes.title.deleted",{what:l});if(e&&t&&s&&t!==s)return r("changes.title.renamed",{kind:a,before:t,after:s,object:e});let d=s||t;return e&&d?r("changes.title.changed_named",{kind:a,name:d,object:e}):r("changes.title.changed",{what:l})}function Ue(n){return n.differs?.length?r("changes.done_differs",{fields:n.differs.join(", ")}):r("changes.done")}function Be(n){if(!n.deletion)return o;let e=n.attached??[],t=n.referrers??[];return i`${e.length?i`<p class="note">${r("changes.kept.title")}</p>
          <div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${r("common.column.field")}</th>
                  <th>${r("changes.kept.column.value")}</th>
                </tr>
              </thead>
              <tbody>
                ${e.map(s=>i`<tr><td>${s.field}</td><td><code>${s.value}</code></td></tr>`)}
              </tbody>
            </table>
          </div>`:i`<p class="note">${r("changes.kept.unrecorded")}</p>`}
    <p class="note">${r("changes.referrers.title")}</p>
    ${t.length?i`<ul class="note">
          ${t.map(s=>i`<li><code>${s}</code></li>`)}
        </ul>`:i`<p class="note">${r("changes.referrers.none")}</p>`}`}var Jr=1e4;function Kr(n){return n<60?r("common.age.seconds",{s:n}):r("common.age.minutes",{m:Math.floor(n/60),s:n%60})}function Zr(n){return n.change?n.change.creation?r("approvals.verb.creates"):r(n.change.deletion?"approvals.verb.deletes":"approvals.verb.changes"):""}var wt=class extends v{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=[y,f`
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
    .swatch {
      width: 1.2em;
      height: 1.2em;
      vertical-align: -0.2em;
      margin-inline-start: var(--ha-space-2);
    }
    .swatch rect {
      stroke: var(--divider-color);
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
      margin-right: var(--ha-space-2);
    }
    .alert {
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
      margin: var(--ha-space-2) 0;
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
  `];connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Jr)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await X();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await Fn(e,t),this.message=t?r("approvals.done.approved"):r("approvals.done.denied"),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.busy="",await this.load()}}}render(){return i`
      ${this.error?g("error",this.error):o}
      ${this.failure?g("error",this.failure):o}
      ${this.message?g("success",this.message):o}
      ${this.waiting?this.renderList(this.waiting):o}
    `}renderList(e){return e.length===0?i`<p>${r("approvals.empty")}</p>`:e.map(t=>this.renderCall(t))}renderSwatch(e){return i`<svg class="swatch" viewBox="0 0 16 16" role="img" aria-label=${r("approvals.swatch",{colour:e})}>
      <rect x="0.5" y="0.5" width="15" height="15" rx="3" fill=${e}></rect>
    </svg>`}renderCall(e){let t=e.change;return i`<section>
      <p><strong>${e.summary}</strong>${e.colour?this.renderSwatch(e.colour):o}</p>
      <dl>
        ${e.entities.map(s=>i`<dt>${s.kind==="app"?r("common.label.app"):r("common.label.entity")}</dt>
              <dd>${s.id}${s.name?` — ${s.name}`:""}</dd>
              ${s.kind==="app"?o:i`<dt>${r("approvals.label.state_now")}</dt>
                    <dd>${s.known?s.state:r("approvals.state_unknown")}</dd>`}
              ${s.rules?.length?i`<dt>${r("approvals.label.decided_by")}</dt>
                    <dd>
                      ${s.use?`${je(s.use,s.id)}: `:""}${s.rules.join(", ")}
                    </dd>`:o}
              ${s.unlisted?i`<dt>${r("approvals.label.source")}</dt>
                    <dd>${r("approvals.source_unlisted")}</dd>`:o}`)}
        ${t?i`<dt>${Zr(e)}</dt>
              <dd>${R(t.kind)}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:o}
        <dt>${r("approvals.label.requested_by")}</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>${r("common.label.tool")}</dt>
        <dd>${e.tool}</dd>
        <dt>${r("approvals.label.arguments")}</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>${r("common.label.waiting_since")}</dt>
        <dd>${Kr(e.waiting_seconds)}</dd>
      </dl>
      ${t?i`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${r("common.column.field")}</th>
                    <th>${t.creation?"—":r("approvals.column.now")}</th>
                    <th>${t.deletion?"—":r("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(s=>this.renderRow(s))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${r(t.creation?"approvals.note.creation":t.deletion?"approvals.note.deletion":"approvals.note.update")}
              ${t.note??""}
            </p>
            ${Be(t)}`:o}
      ${e.system?g("warning",r("approvals.note.system"),r("approvals.title.system")):o}
      <p class="note">${r("approvals.note.summary")}</p>
      <button class="accent" ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!0)}}>
        ${this.busy===e.id?r("common.sending"):r("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>{this.decide(e.id,!1)}}>${r("common.deny")}</button>
    </section>`}renderRow(e){return i`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?i`<code>${e.before}</code>`:o}</td>
      <td>${e.in_after?i`<code>${e.after}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-approvals",wt);function tr(n,e,t,s=(a,l)=>l){let a=[];for(let[l,d]of n){let c=e.find(h=>h.name===l);for(let h of d){let b;c!==void 0?b=`${c.label}: ${s(l,h)}`:b=t.find(u=>u.name===l&&u.value===h)?.label??`${l}: ${h}`,a.push({name:l,value:h,label:b})}}return a}var kt=[25,50,200],Ve=kt[0],Gr=300,Qr=new Set(["q","limit","after"]);function re(){let n=location.hash.replace(/^#\/?/,""),e=n.indexOf("?");return e<0?[n,""]:[n.slice(0,e),n.slice(e+1)]}var q=f`
  airlock-list {
    display: block;
  }
  .list-bar {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-2);
    align-items: center;
    margin-bottom: var(--ha-space-2);
  }
  .list-bar input[type="search"] {
    flex: 1 1 14rem;
    min-width: 10rem;
  }
  details.facet {
    position: relative;
  }
  details.facet > summary {
    list-style: none;
    cursor: pointer;
    background: var(--card-background-color);
  }
  details.facet > summary::-webkit-details-marker {
    display: none;
  }
  details.facet[open] > summary,
  details.facet.active > summary {
    border-color: var(--primary-color);
    color: var(--primary-color);
  }
  .facet-panel {
    position: absolute;
    z-index: 2;
    top: calc(100% + 4px);
    left: 0;
    min-width: 14rem;
    max-width: 22rem;
    max-height: 18rem;
    overflow-y: auto;
    padding: var(--ha-space-2);
    background: var(--card-background-color);
    border: 1px solid var(--divider-color);
    border-radius: var(--ha-border-radius-md);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
  }
  .facet-value {
    display: flex;
    gap: var(--ha-space-2);
    align-items: baseline;
    padding: 2px 0;
    cursor: pointer;
  }
  .facet-value span.name {
    flex: 1;
    overflow-wrap: anywhere;
  }
  .facet-value span.count,
  .list-count,
  .list-note {
    color: var(--secondary-text-color);
    font-size: var(--ha-font-size-s);
  }
  .chips,
  .saved {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-1) var(--ha-space-2);
    align-items: center;
    margin-bottom: var(--ha-space-2);
  }
  /* A chosen value or a saved filter is a chip (controls.ts) on the quiet
     fill; its buttons are part of the chip, not buttons of their own: the
     remove button a small round icon, a saved filter's name a link. */
  .chip.chip-filter {
    padding-right: var(--ha-space-1);
    background: var(--ha-color-fill-neutral-quiet-resting);
  }
  .chip-filter button.remove {
    min-height: 0;
    width: 24px;
    height: 24px;
    padding: 0;
    border-radius: var(--ha-border-radius-pill);
    background-color: transparent;
    color: var(--secondary-text-color);
  }
  .chip-filter button.remove:not(:disabled):hover {
    background-color: var(--ha-color-fill-neutral-quiet-hover);
  }
  .chip-filter button.name {
    min-height: 0;
    padding: 0;
    border-radius: 0;
    background-color: transparent;
    font-size: inherit;
    color: var(--primary-color);
  }
  .chip-filter button.name:not(:disabled):hover {
    background-color: transparent;
    text-decoration: underline;
  }
  .list-columns {
    display: grid;
    grid-template-columns: minmax(10rem, 14rem) minmax(0, 1fr);
    gap: var(--ha-space-4);
  }
  .list-columns aside h4 {
    margin: var(--ha-space-3) 0 var(--ha-space-1);
    font-size: var(--ha-font-size-m);
    font-weight: var(--ha-font-weight-medium);
    color: var(--secondary-text-color);
  }
  .list-columns aside h4:first-child {
    margin-top: 0;
  }
  .list-columns aside .facet-values {
    max-height: 14rem;
    overflow-y: auto;
  }
  @media (max-width: 720px) {
    .list-columns {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  .list-rows {
    border-top: 1px solid var(--divider-color);
  }
  .list-row {
    border-bottom: 1px solid var(--divider-color);
    padding: var(--ha-space-2) 0;
  }
  .list-row.expandable > .list-line {
    cursor: pointer;
  }
  .list-row.expandable > .list-line:hover,
  .list-row.open > .list-line {
    background: var(--secondary-background-color);
  }
  .list-detail {
    padding: var(--ha-space-2) var(--ha-space-3);
  }
  .list-group {
    padding: var(--ha-space-3) 0 var(--ha-space-1);
    font-weight: var(--ha-font-weight-medium);
    color: var(--secondary-text-color);
    border-bottom: 1px solid var(--divider-color);
  }
  .list-pager {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-2);
    align-items: center;
    margin: var(--ha-space-3) 0;
  }
  .list-pager .spacer {
    flex: 1;
  }
  .list-error {
    margin-bottom: var(--ha-space-3);
  }
`,yt=class extends v{static properties={view:{},route:{},layout:{},facets:{attribute:!1},choices:{attribute:!1},fetch:{attribute:!1},extra:{attribute:!1},renderItem:{attribute:!1},renderDetail:{attribute:!1},key:{attribute:!1},groupOf:{attribute:!1},facetLabel:{attribute:!1},countLabel:{attribute:!1},onExpand:{attribute:!1},empty:{},answer:{state:!0},error:{state:!0},loading:{state:!0},q:{state:!0},selected:{state:!0},limit:{state:!0},cursors:{state:!0},open:{state:!0},saved:{state:!0},savedError:{state:!0},naming:{state:!0}};request=0;started=!1;extraText="";searchTimer;onHash=()=>this.adoptHash();constructor(){super(),this.view="audit",this.route="",this.layout="chips",this.facets=[],this.choices=[],this.fetch=void 0,this.extra=void 0,this.renderItem=()=>o,this.renderDetail=void 0,this.key=e=>String(e),this.groupOf=void 0,this.facetLabel=void 0,this.countLabel=void 0,this.onExpand=void 0,this.empty="",this.answer=void 0,this.error="",this.loading=!1,this.q="",this.selected=new Map,this.limit=Ve,this.cursors=[""],this.open=new Set,this.saved=[],this.savedError="",this.naming=!1}createRenderRoot(){return this}connectedCallback(){super.connectedCallback(),window.addEventListener("hashchange",this.onHash)}disconnectedCallback(){super.disconnectedCallback(),window.removeEventListener("hashchange",this.onHash),window.clearTimeout(this.searchTimer)}willUpdate(e){if(!e.has("extra"))return;let t=this.extra?.toString()??"";t!==this.extraText&&(this.extraText=t,this.started&&this.first())}updated(){if(this.started||this.fetch===void 0)return;this.started=!0;let[e,t]=re();e===this.route&&this.setQuery(t),this.loadSaved(),this.load()}reload(){this.load()}adoptHash(){let[e,t]=re();if(!(e!==this.route||t===this.queryText())){if(t===""){this.writeHash();return}this.setQuery(t),this.first()}}setQuery(e){let t=new URLSearchParams(e),s=new Map;for(let[l,d]of t){if(Qr.has(l)||d==="")continue;let c=s.get(l)??[];c.includes(d)||c.push(d),s.set(l,c)}this.selected=s,this.q=t.get("q")??"";let a=Number(t.get("limit")??Ve);this.limit=kt.includes(a)?a:Ve}query(){let e=new URLSearchParams;this.q.trim()!==""&&e.set("q",this.q.trim());for(let[t,s]of this.selected)for(let a of s)e.append(t,a);return this.limit!==Ve&&e.set("limit",String(this.limit)),e}queryText(){return this.query().toString()}writeHash(){let[e]=re();if(e!==this.route)return;let t=this.queryText();history.replaceState(null,"",`#/${this.route}${t?`?${t}`:""}`)}filtered(){return this.q.trim()!==""||this.selected.size>0}first(){this.cursors=[""],this.open=new Set,this.writeHash(),this.load()}async load(){let e=this.fetch;if(e===void 0)return;let t=++this.request,s=this.query();s.set("limit",String(this.limit));for(let[l,d]of this.extra??[])s.append(l,d);let a=this.cursors[this.cursors.length-1]??"";a!==""&&s.set("after",a),this.loading=!0;try{let l=await e(s);if(t!==this.request)return;this.answer=l,this.error="",this.dispatchEvent(new CustomEvent("airlock-list-answer",{detail:l}))}catch(l){t===this.request&&(this.answer=void 0,this.error=l instanceof Error?l.message:String(l),a!==""&&(this.cursors=[""],this.load()))}finally{t===this.request&&(this.loading=!1)}}async loadSaved(){try{this.saved=(await On()).filters[this.view]??[],this.savedError=""}catch(e){this.savedError=e instanceof Error?e.message:String(e)}}onSearch(e){this.q=e.target.value,this.cursors=[""],window.clearTimeout(this.searchTimer),this.searchTimer=window.setTimeout(()=>this.first(),Gr)}toggle(e,t){let s=new Map(this.selected),a=s.get(e)??[],l=a.includes(t)?a.filter(d=>d!==t):[...a,t];l.length>0?s.set(e,l):s.delete(e),this.selected=s,this.first()}clear(){window.clearTimeout(this.searchTimer),this.q="",this.selected=new Map,this.first()}onLimit(e){this.limit=Number(e.target.value),this.first()}older(){let e=this.answer?.next??"";e!==""&&(this.cursors=[...this.cursors,e],this.open=new Set,this.load())}newer(){this.cursors.length<=1||(this.cursors=this.cursors.slice(0,-1),this.open=new Set,this.load())}applySaved(e){this.setQuery(e.query),this.first()}async save(e){e.preventDefault();let t=new FormData(e.target),s=String(t.get("name")??"").trim();if(s!=="")try{this.saved=(await qn(this.view,s,this.queryText())).filters[this.view]??[],this.savedError="",this.naming=!1}catch(a){this.savedError=a instanceof Error?a.message:String(a)}}async removeSaved(e){try{this.saved=(await Mn(this.view,e.name)).filters[this.view]??[],this.savedError=""}catch(t){this.savedError=t instanceof Error?t.message:String(t)}}toggleRow(e){let t=this.key(e),s=new Set(this.open);s.has(t)?s.delete(t):(s.add(t),this.onExpand?.(e)),this.open=s}label(e,t){return this.facetLabel?.(e,t)||t.name||t.value||r("list.value.none")}values(e){let s=[...this.answer?.facets?.[e]??[]];for(let a of this.selected.get(e)??[])s.some(l=>l.value===a)||s.push({value:a,count:0});return s}render(){let e=this.layout==="columns"?o:this.facets.map(s=>this.renderFacetChip(s)),t=i`
      <div class="list-bar">
        <input
          type="search"
          .value=${this.q}
          placeholder=${r("list.search")}
          aria-label=${r("list.search")}
          autocomplete="off"
          @input=${this.onSearch}
        />
        ${e}
      </div>
      ${this.renderSelection()} ${this.renderSaved()}
      ${this.error?i`<div class="list-error">${g("error",this.error)}</div>`:o}
      ${this.answer?this.renderAnswer(this.answer):this.loading?i`<p class="list-note">${r("list.loading")}</p>`:o}
    `;return this.layout!=="columns"?t:i`<div class="list-columns">
      <aside>${this.facets.map(s=>this.renderFacetColumn(s))}</aside>
      <div>${t}</div>
    </div>`}renderValue(e,t){let s=(this.selected.get(e)??[]).includes(t.value);return i`<label class="facet-value">
      <input type="checkbox" .checked=${s} @change=${()=>this.toggle(e,t.value)} />
      <span class="name">${this.label(e,t)}</span>
      <span class="count">${t.count}</span>
    </label>`}renderFacetChip(e){let t=this.values(e.name),s=(this.selected.get(e.name)??[]).length;return i`<details class="facet ${s>0?"active":""}">
      <summary class="chip">${e.label}${s>0?` (${s})`:""} ▾</summary>
      <div class="facet-panel">
        ${t.length===0?i`<span class="list-note">${r("list.facet.none")}</span>`:t.map(a=>this.renderValue(e.name,a))}
      </div>
    </details>`}renderFacetColumn(e){let t=this.values(e.name);return i`<h4>${e.label}</h4>
      <div class="facet-values">
        ${t.length===0?i`<span class="list-note">${r("list.facet.none")}</span>`:t.map(s=>this.renderValue(e.name,s))}
      </div>`}renderSelection(){if(!this.filtered())return o;let e=(s,a)=>this.label(s,this.values(s).find(l=>l.value===a)??{value:a,count:0}),t=tr(this.selected,this.facets,this.choices,e).map(s=>i`<span class="chip chip-filter"
          >${s.label}<button
            type="button"
            class="remove"
            aria-label=${r("list.filter.remove")}
            @click=${()=>this.toggle(s.name,s.value)}
          >
            ×
          </button></span
        >`);return i`<div class="chips">
      ${t}
      <button type="button" class="plain s" @click=${this.clear}>${r("list.filter.clear")}</button>
    </div>`}renderSaved(){return i`<div class="saved">
      ${this.saved.length>0?i`<span class="list-note">${r("list.saved.label")}</span>`:o}
      ${this.saved.map(e=>i`<span class="chip chip-filter"
            ><button type="button" class="name" title=${e.query} @click=${()=>this.applySaved(e)}>${e.name}</button
            ><button type="button" class="remove" aria-label=${r("list.saved.delete",{name:e.name})} @click=${()=>{this.removeSaved(e)}}>
              ×
            </button></span
          >`)}
      ${this.naming?i`<form @submit=${this.save}>
            <input name="name" maxlength="64" required placeholder=${r("list.saved.name")} aria-label=${r("list.saved.name")} />
            <button type="submit" class="s">${r("list.saved.store")}</button>
            <button type="button" class="plain s" @click=${()=>this.naming=!1}>${r("common.cancel")}</button>
          </form>`:this.filtered()?i`<button type="button" class="s" @click=${()=>this.naming=!0}>${r("list.saved.save")}</button>`:o}
    </div>
    ${this.savedError?i`<div class="list-error">${g("error",this.savedError)}</div>`:o}`}renderAnswer(e){let t=e.items??[],s=this.renderPager(e,t.length);if(t.length===0){let a=this.cursors.length>1?r("list.empty_older"):this.filtered()?r("list.empty_filtered"):this.empty;return i`${this.cursors.length>1?s:o}
        <p>${a}</p>`}return i`${s}
      <div class="list-rows">${this.renderRows(t)}</div>
      ${s}`}renderRows(e){let t=[],s;for(let a of e){if(this.groupOf!==void 0){let l=this.groupOf(a);l!==s&&(s=l,t.push(i`<div class="list-group">${l}</div>`))}t.push(this.renderRow(a))}return t}renderRow(e){if(this.renderDetail===void 0)return i`<div class="list-row">${this.renderItem(e)}</div>`;let t=this.open.has(this.key(e));return i`<div class="list-row expandable ${t?"open":""}">
      <div
        class="list-line"
        role="button"
        tabindex="0"
        aria-expanded=${t?"true":"false"}
        @click=${()=>this.toggleRow(e)}
        @keydown=${s=>{(s.key==="Enter"||s.key===" ")&&(s.preventDefault(),this.toggleRow(e))}}
      >
        ${this.renderItem(e)}
      </div>
      ${t?i`<div class="list-detail">${this.renderDetail(e)}</div>`:o}
    </div>`}renderPager(e,t){let s=(this.cursors.length-1)*this.limit,a=t>0?s+1:0;return i`<div class="list-pager">
      <span class="list-count">${this.countLabel?.(e,t)??r("list.count",{from:a,to:s+t,total:e.total})}</span>
      <span class="spacer"></span>
      <button type="button" class="plain" ?disabled=${this.loading||this.cursors.length<=1} @click=${this.newer}>${r("list.newer")}</button>
      <button type="button" class="plain" ?disabled=${this.loading||(e.next??"")===""} @click=${this.older}>${r("list.older")}</button>
      <select aria-label=${r("list.page_size")} @change=${this.onLimit}>
        ${kt.map(l=>i`<option value=${l} ?selected=${l===this.limit}>${r("list.per_page",{count:l})}</option>`)}
      </select>
    </div>`}};customElements.define("airlock-list",yt);var nr=400;function $t(n){if(n==null)return"";let e=JSON.stringify(n),t=Array.from(e);return t.length>nr?`${t.slice(0,nr).join("")} …`:e}async function K(){let n=new Map;try{for(let e of(await J()).clients??[])e.name&&n.set(e.id,e.name)}catch{}return n}var _t=class extends v{static properties={chain:{state:!0},names:{state:!0},confirm:{state:!0},busy:{state:!0},message:{state:!0},failure:{state:!0}};fetchList=e=>ge(e);constructor(){super(),this.chain=void 0,this.names=new Map,this.confirm=0,this.busy=!1,this.message="",this.failure=""}static styles=[y,q,f`
      :host {
        display: block;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      .ok {
        color: var(--success-color);
      }
      .alert {
        margin-bottom: var(--ha-space-3);
      }
      .note,
      small {
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      .record {
        display: grid;
        grid-template-columns: 4rem 11rem minmax(6rem, 1fr) minmax(6rem, 1fr) minmax(6rem, 1fr);
        gap: var(--ha-space-1) var(--ha-space-3);
        font-size: var(--ha-font-size-s);
        padding: 0 var(--ha-space-1);
      }
      .record > span {
        overflow-wrap: anywhere;
      }
      .deny {
        color: var(--error-color);
      }
      .record.open > span:nth-child(3),
      .record.announced > span:nth-child(3) {
        font-style: italic;
      }
      .segments {
        margin-bottom: var(--ha-space-3);
        font-size: var(--ha-font-size-s);
      }
      .segments summary {
        cursor: pointer;
      }
      .segment {
        display: grid;
        grid-template-columns: 10rem minmax(0, 2fr) 5rem minmax(0, 1fr) max-content;
        gap: var(--ha-space-1) var(--ha-space-3);
        padding: var(--ha-space-1) 0;
        border-bottom: 1px solid var(--divider-color);
      }
      .segment .confirm {
        grid-column: 1 / -1;
      }
      .pair {
        color: var(--secondary-text-color);
      }
      .pair.unknown,
      dd.unknown,
      .record.unknown > span:nth-child(3) {
        color: var(--warning-color);
      }
      @media (max-width: 720px) {
        .record {
          grid-template-columns: 3rem minmax(0, 1fr) minmax(0, 1fr);
        }
      }
      dl {
        display: grid;
        grid-template-columns: max-content minmax(0, 1fr);
        gap: var(--ha-space-1) var(--ha-space-3);
        margin: 0;
        font-size: var(--ha-font-size-s);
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
    `];connectedCallback(){super.connectedCallback(),K().then(e=>this.names=e)}reload(){this.renderRoot.querySelector("airlock-list")?.reload()}onAnswer(e){this.chain={verified:e.detail.verified,broken:e.detail.broken??"",open:e.detail.open??[],unknown:e.detail.unknown??[],first:e.detail.first??0,last:e.detail.last??0,segments:e.detail.segments??[]}}clientLabel(e){let t=this.names.get(e);return t?`${t} (${e})`:e}render(){let e=[{name:"decision",label:r("audit.label.decision")},{name:"client",label:r("common.label.application")},{name:"tool",label:r("audit.label.tool")},{name:"event",label:r("audit.column.event")},{name:"rule",label:r("list.facet.rule")}];return i`
      ${this.chain?this.renderChain(this.chain):o}
      <p class="note">${r("audit.note")}</p>
      <airlock-list
        view="audit"
        route="activity/audit"
        layout="chips"
        .empty=${r("audit.empty")}
        .facets=${e}
        .choices=${[{name:"announcements",value:"hide",label:r("audit.filter.writes_once")}]}
        .fetch=${this.fetchList}
        .key=${t=>String(t.seq)}
        .renderItem=${t=>this.renderRecord(t)}
        .renderDetail=${t=>this.renderDetail(t)}
        .countLabel=${(t,s)=>this.countLabel(t,s)}
        .facetLabel=${(t,s)=>this.facetLabel(t,s.value)}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}countLabel(e,t){if(e.segments?.length)return r("audit.count",{shown:t,total:e.total,first:e.first??0,last:e.last??0})}facetLabel(e,t){switch(e){case"client":return this.clientLabel(t);case"decision":return t?te(t):"";case"event":return t?me(t):""}return""}renderChain(e){if(e.broken)return i`${g("error",r("audit.broken.detail",{reason:e.broken}),r("audit.broken.title"))}${this.renderSegments(e.segments)}`;let t=e.unknown.length,s=e.open.length,a=e.segments.length>0?k("audit.intact_part",e.verified,{first:e.first,last:e.last}):k("audit.intact",e.verified);return i`<p class="ok">${a}</p>
      ${this.renderSegments(e.segments)}
      ${t>0?g("warning",i`${k("audit.unknown",t)} <a href="#/activity/audit?event=outcome_unknown">${r("audit.unknown.link")}</a>`,r("audit.unknown.title")):o}
      ${s>0?i`<p class="note">${k("audit.open",s,{records:e.open.map(l=>l.seq).join(", ")})}</p>`:o}`}async removeFiles(e){if(!this.busy){if(this.confirm!==e){this.confirm=e;return}this.confirm=0,this.busy=!0;try{await Nn(e),this.message=r("audit.remove.done",{last:e}),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}this.busy=!1,this.renderRoot.querySelector("airlock-list")?.reload()}}renderRemove(e){if(!e.last||e.state!=="unchecked"&&e.state!=="verified"&&e.state!=="broken")return i`<span></span>`;let t=e.last;return this.confirm!==t?i`<button class="plain" ?disabled=${this.busy} @click=${()=>{this.removeFiles(t)}}>${r("audit.remove.button")}</button>`:i`<span></span>
      <div class="confirm" role="alert">
        <p>${r("audit.remove.confirm",{last:t})}</p>
        <button class="danger" ?disabled=${this.busy} @click=${()=>{this.removeFiles(t)}}>${r("audit.remove.button_confirm")}</button>
        <button class="plain" @click=${()=>this.confirm=0}>${r("common.cancel")}</button>
      </div>`}renderSegments(e){if(e.length===0)return o;let t=e.filter(s=>s.state==="broken"||s.state==="missing");return i`${t.length>0?g("error",t.map(s=>i`<div>${rr(s)}: ${sr(s)}${s.reason?` (${s.reason})`:""}</div>`),r("audit.segments.wrong")):o}
      ${this.failure?g("error",this.failure):o}
      ${this.message?i`<p class="ok" role="status">${this.message}</p>`:o}
      <details class="segments">
        <summary>${k("audit.segments",e.filter(s=>s.file).length)}</summary>
        <p class="note">${r("audit.segments.note")}</p>
        ${e.map(s=>i`<div class="segment">
              <span>${rr(s)}</span>
              <span>${s.from?i`${$(s.from)}${s.to?i` – ${$(s.to)}`:o}`:o}</span>
              <span>${s.bytes?r("audit.segments.size",{size:(s.bytes/(1<<20)).toFixed(1)}):""}</span>
              <span
                >${sr(s)}${(s.missing??[]).map(a=>i`<br />${r("audit.segments.gone_before",{first:a.first,last:a.last})}`)}</span
              >
              ${this.renderRemove(s)}
            </div>`)}
      </details>`}renderMark(e){switch(qe(e)){case"announced":return i`<br /><small class="pair">${r("audit.mark.announced",{seq:e.pair?.seq??""})}</small>`;case"open":return i`<br /><small class="pair">${r("audit.mark.open")}</small>`;case"unknown":return i`<br /><small class="pair unknown">${r("audit.mark.unknown")}</small>`;case"outcome":return i`<br /><small class="pair">${r("audit.mark.outcome",{seq:e.intent??e.pair?.seq??""})}</small>`}return o}renderPair(e){let t=qe(e);if(e.phase==="intent"){let l=e.pair?r("audit.pair.record_event",{seq:e.pair.seq,event:me(e.pair.event)}):r("audit.pair.none");return i`<dt>${r("audit.label.outcome")}</dt>
        <dd class=${t==="unknown"?"unknown":""}>${l}</dd>`}let s=e.intent??e.pair?.seq;if(t==="alone"||s===void 0)return o;let a=$t(e.pair?.arguments);return i`<dt>${r("audit.label.announced")}</dt>
      <dd>${r("audit.pair.record",{seq:s})}</dd>
      ${a?i`<dt>${r("audit.label.announced_arguments")}</dt>
            <dd><code>${a}</code></dd>`:o}`}renderRecord(e){return i`<div class="record ${qe(e)}">
      <span>${e.seq}</span>
      <span title=${x(e.time)}>${$(e.time)}</span>
      <span
        >${Oe(e)}${this.renderMark(e)}${e.client?i`<br /><small>${this.clientLabel(e.client)}</small>`:o}</span
      >
      <span>${e.tool??""}</span>
      <span class=${e.decision==="deny"?"deny":""}
        >${e.decision?te(e.decision):""}${e.omitted?` · ${r("audit.omitted",{count:e.omitted})}${Xn(e)}`:""}</span
      >
    </div>`}renderDetail(e){let t=$t(e.arguments),s=e.rules??[];return i`<dl>
      ${this.renderPair(e)}
      ${e.carried?i`<dt>${r("audit.label.carried")}</dt>
            <dd>
              ${r("audit.pair.record_event",{seq:e.carried.seq,event:me(e.carried.event)})}, ${$(e.carried.time)}
              ${e.carried.decision?i`<br />${te(e.carried.decision)}`:o}
              ${e.carried.approver?i`<br />${r("approvals.label.decided_by")}: ${e.carried.approver}`:o}
              ${e.carried.result?i`<br />${e.carried.result}`:o}
              <br /><code>${$t(e.carried.arguments)}</code>
            </dd>`:o}
      ${t?i`<dt>${r("audit.label.arguments")}</dt>
            <dd><code>${t}</code></dd>`:o}
      ${s.length>0?i`<dt>${r("common.label.rules")}</dt>
            <dd>${s.join(", ")}</dd>`:o}
      ${e.approver?i`<dt>${r("approvals.label.decided_by")}</dt>
            <dd>${e.approver}</dd>`:o}
      ${e.session?i`<dt>${r("audit.label.session")}</dt>
            <dd><code>${e.session}</code></dd>`:o}
      ${e.result?i`<dt>${r("audit.column.result")}</dt>
            <dd>${e.result}</dd>`:o}
      ${e.files?.length?i`<dt>${r("audit.label.files")}</dt>
            <dd>
              ${e.files.map(a=>i`<div>${Yr(a)}${a.sha256?i`<br /><code>${a.sha256}</code>`:o}</div>`)}
            </dd>`:o}
      ${e.duration_ms?i`<dt>${r("audit.label.duration")}</dt>
            <dd>${r("audit.duration",{ms:e.duration_ms})}</dd>`:o}
      ${e.diff?i`<dt>${r("audit.label.diff")}</dt>
            <dd><code>${e.diff}</code></dd>`:o}
      ${e.rules_hash?i`<dt>${r("audit.label.rules_hash")}</dt>
            <dd><code>${e.rules_hash}</code></dd>`:o}
      <dt>${r("audit.label.hash")}</dt>
      <dd><code>${e.hash}</code></dd>
    </dl>`}};function rr(n){return n.last?r("audit.segments.records",{first:n.first,last:n.last}):r("audit.segments.from",{first:n.first})}function sr(n){switch(n.state){case"active":return r("audit.segments.active");case"unchecked":return r("audit.segments.unchecked");case"verified":return r("audit.segments.verified");case"broken":return r("audit.segments.broken");case"missing":return r("audit.segments.missing");case"removed":return r("audit.segments.removed",{by:n.by??"",record:n.record??""})}}function Yr(n){let e=n.path===""||n.path==="."?r("audit.file.root"):n.path;return n.op==="list"?r("audit.file.list",{path:e,shown:n.shown??0,hidden:n.hidden??0}):r("audit.file.read",{path:e,bytes:n.bytes??0,redactions:n.redactions??0})}customElements.define("airlock-audit",_t);var xt=class extends v{static properties={header:{},collapsible:{type:Boolean}};constructor(){super(),this.header="",this.collapsible=!1}static styles=f`
    :host {
      display: block;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-card-border-radius);
    }
    h3 {
      margin: 0;
      padding: var(--ha-space-4) var(--ha-space-4) 0;
      font-size: 24px;
      font-weight: 400;
    }
    .content {
      padding: var(--ha-space-4);
    }
    summary {
      cursor: pointer;
      padding: var(--ha-space-4);
    }
    summary h3 {
      display: inline;
      padding: 0;
    }
    details[open] > summary {
      padding-bottom: 0;
    }
  `;render(){return this.collapsible?i`<details>
        <summary><h3>${this.header}</h3></summary>
        <div class="content"><slot></slot></div>
      </details>`:i`${this.header?i`<h3>${this.header}</h3>`:null}
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",xt);function At(n){let e=n.change;return Ie(e.kind,e.object??"",e.name_after||e.name_before||"")}var ir=["scene","script","automation"];function Xr(n){let e=`changes.check.${n}`;return P(e)?r(e):n}function es(n){let e=`list.change_state.${n}`;return P(e)?r(e):n}var St=class extends v{static properties={names:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},confirm:{state:!0},revision:{attribute:!1},session:{attribute:!1},made:{state:!0},acts:{state:!0}};reads=0;fetchList=e=>mt(e);constructor(){super(),this.names=new Map,this.failure="",this.message="",this.busy="",this.confirm="",this.revision=void 0,this.session=void 0,this.made=void 0,this.acts=[]}static styles=[y,Fe,q,f`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    .alert {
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
      margin: var(--ha-space-2) 0;
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    h3 {
      margin: var(--ha-space-3) 0 var(--ha-space-2);
      font-size: var(--ha-font-size-m);
    }
    .made {
      overflow-wrap: anywhere;
      padding: var(--ha-space-3) 0;
      border-top: 1px solid var(--divider-color);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
  `];connectedCallback(){super.connectedCallback(),K().then(e=>this.names=e)}willUpdate(e){e.has("session")&&(this.made=void 0,this.acts=[],this.confirm="",this.message="",this.failure="")}updated(e){if(this.session!==void 0){(e.has("revision")||e.has("session"))&&this.load();return}e.has("revision")&&e.get("revision")!==void 0&&this.load()}load(){if(this.session!==void 0){this.loadSession(this.session);return}this.renderRoot.querySelector("airlock-list")?.reload()}async loadSession(e){let t=++this.reads;try{let[s,a]=await Promise.allSettled([mt(new URLSearchParams({session:e,limit:"200"})),Sn(e)]);t===this.reads&&(this.made=s.status==="fulfilled"?s.value.items??[]:this.made,this.acts=a.status==="fulfilled"?a.value.acts:this.acts);for(let l of[s,a])if(l.status==="rejected")throw l.reason}catch(s){this.failure=s instanceof Error?s.message:String(s)}}async undo(e){if(this.busy===""){if(this.confirm!==e){this.confirm=e;return}this.confirm="",this.busy=e;try{this.message=Ue(await He(e)),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t),this.busy="",this.load()}}}async forget(e){if(this.busy!=="")return;let t=`forget:${e.id}`;if(this.confirm!==t){this.confirm=t;return}this.confirm="",this.busy=t;try{await Dn(e.id),this.message=r("changes.forget.done",{what:At(e)}),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s),this.busy="",this.load()}}renderForget(e){let t=`forget:${e.id}`;return this.confirm!==t?i`<button class="plain" ?disabled=${this.busy!==""} @click=${()=>{this.forget(e)}}>
        ${this.busy===t?r("changes.button.forgetting"):r("changes.button.forget")}
      </button>`:i`<p class="confirm" role="alert">${r("changes.forget.confirm",{what:At(e)})}</p>
      <button class="danger" ?disabled=${this.busy!==""} @click=${()=>{this.forget(e)}}>
        ${r("changes.button.forget_confirm")}
      </button>
      <button class="plain" @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`}clientLabel(e,t){let s=t||this.names.get(e);return s?`${s} (${e})`:e}render(){let e=[{name:"kind",label:r("list.facet.kind")},{name:"client",label:r("common.label.application")},{name:"tool",label:r("common.label.tool")},{name:"state",label:r("list.facet.state")}];return i`
      ${this.failure?g("error",this.failure):o}
      ${this.message?g("success",this.message):o}
      ${this.session===void 0?this.renderList(e):this.renderSession()}
    `}renderSession(){if(this.made===void 0)return o;let e=this.made.filter(a=>ir.includes(a.change.kind)),t=this.made.filter(a=>!ir.includes(a.change.kind));if(this.made.length+this.acts.length===0)return i`<p class="note">${r("session.no_changes")}</p>`;let s=a=>i`<div class="made">${this.renderChange(a)}</div>`;return i`${e.length===0?o:i`<h3>${r("session.made.acting")}</h3>${e.map(s)}`}
    ${t.length===0?o:i`${e.length+this.acts.length===0?o:i`<h3>${r("session.made.quiet")}</h3>`}${t.map(s)}`}
    ${this.acts.length===0?o:i`<h3>${r("session.made.acts")}</h3>
          ${this.acts.map(a=>this.renderAct(a))}`}`}renderAct(e){let t=e.arguments&&Object.keys(e.arguments).length>0?JSON.stringify(e.arguments):"";return i`<div class="made">
      <strong>${e.tool}</strong> ${t?i`<code>${t}</code>`:o}
      <br /><small><span title=${x(e.time)}>${$(e.time)}</span> · ${e.result.startsWith("ok:")?r("session.act.done"):e.result||r("session.act.open")}</small>
    </div>`}renderList(e){return i`<p class="note">${r("changes.note")}</p>
      <airlock-list
        view="changes"
        route="activity/changes"
        layout="chips"
        .empty=${r("changes.empty")}
        .facets=${e}
        .fetch=${this.fetchList}
        .key=${t=>t.id}
        .renderItem=${t=>this.renderChange(t)}
        .facetLabel=${(t,s)=>t==="client"?this.clientLabel(s.value,s.name):t==="state"?es(s.value):t==="kind"?R(s.value):""}
      ></airlock-list>
    `}renderChange(e){let t=e.change;return i`<section>
      <p>
        <strong>${er(t)}</strong>
        ${e.failed?i`<span class="warn">${r("changes.not_made",{reason:e.failed})}</span>`:e.undone?i`${r("changes.undone")} <span title=${x(e.undone.time)}>${$(e.undone.time)}</span>
                <small title=${e.undone.by}>${r("common.by",{name:e.undone.by_name||e.undone.by})}</small>`:e.forgotten?i`${r("changes.forgotten")}
                  <span title=${x(e.forgotten.time)}>${$(e.forgotten.time)}</span>
                  <small title=${e.forgotten.by}>${r("common.by",{name:e.forgotten.by_name||e.forgotten.by})}</small>`:o}
        ${e.unconfirmed?i`<span class="warn">${r("changes.unconfirmed",{reason:e.unconfirmed})}</span>`:o}
        ${e.restored?i`<span class="warn">${r("changes.restored",{reason:e.restored})}</span>`:o}
        <br /><small
          ><span title=${x(e.time)}>${$(e.time)}</span> ·
          ${this.clientLabel(e.client,e.client_name)} · ${e.tool}${e.session&&this.session===void 0?` · ${r("changes.in_session")}`:""}</small
        >
      </p>
      <details>
        <summary>${r("changes.details")}</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>${r("common.column.field")}</th>
                <th>${r("changes.column.before")}</th>
                <th>${r("changes.column.after")}</th>
              </tr>
            </thead>
            <tbody>
              ${t.rows.map(s=>this.renderRow(s))}
            </tbody>
          </table>
        </div>
        ${Be(t)}
      </details>
      ${e.check&&e.check!=="as_left"?i`<p class=${e.undoable?"note":"warn"} title=${e.check_detail??""}>${Xr(e.check)}</p>`:o}
      ${e.undoable?We({id:e.id,what:At(e),creation:t.creation,empties:t.undo_empties===!0,busy:this.busy,confirm:this.confirm,press:()=>{this.undo(e.id)},cancel:()=>this.confirm=""}):o}
      ${e.forgettable?this.renderForget(e):o}
    </section>`}renderRow(e){return i`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?i`<code>${e.before}</code>`:o}</td>
      <td>${e.in_after?i`<code>${e.after}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-changes",St);function ar(n){return n!==void 0&&n!==""&&!n.startsWith("0001-")}function or(n){return i`<span title=${x(n)}>${$(n)}</span>`}var Et=class extends v{static properties={list:{state:!0},names:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},rulesHash:{attribute:!1},pending:{attribute:!1}};constructor(){super(),this.list=void 0,this.names=new Map,this.error="",this.failure="",this.message="",this.busy=!1,this.rulesHash=void 0,this.pending=void 0}static styles=[y,f`
      :host {
        display: block;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      section.item {
        border-left: 4px solid var(--warning-color);
        padding-left: var(--ha-space-3);
        margin-bottom: var(--ha-space-4);
      }
      .alert {
        margin-bottom: var(--ha-space-3);
      }
      .new {
        color: var(--warning-color);
        font-weight: bold;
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
      code {
        font-size: var(--ha-font-size-s);
      }
      .top {
        display: flex;
        gap: var(--ha-space-2);
        flex-wrap: wrap;
        margin-bottom: var(--ha-space-3);
      }
    `];connectedCallback(){super.connectedCallback(),K().then(e=>this.names=e),this.load()}updated(e){(e.has("rulesHash")&&e.get("rulesHash")!==void 0||e.has("pending")&&e.get("pending")!==void 0)&&this.load()}async load(){try{this.list=await Hn(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}clientLabel(e){let t=this.names.get(e);return t?`${t} (${e})`:e}async acknowledge(e){if(!(this.busy||e.length===0)){this.busy=!0;try{let t=await jn(e.map(s=>({entity_id:s.entity_id,hash:s.hash})));this.message=r("opened.done",{count:t.acknowledged}),this.failure=""}catch(t){if(this.message="",this.failure=t instanceof Error?t.message:String(t),!(t instanceof he))return}finally{this.busy=!1}await this.load()}}render(){let e=this.list?.items??[];return i`
      <div class="top">
        <button ?disabled=${this.busy} @click=${()=>{this.load()}}>${r("opened.load")}</button>
        ${e.length>0?i`<button ?disabled=${this.busy} @click=${()=>{this.acknowledge(e)}}>
              ${r("opened.acknowledge_all")}
            </button>`:o}
      </div>
      ${this.error?g("error",this.error):o}
      ${this.failure?g("error",this.failure):o}
      ${this.message?g("success",this.message):o}
      <p class="note">${r("opened.note")}</p>
      ${this.list?this.renderWatch(this.list.watch,e.length):o}
      ${e.map(t=>this.renderItem(t))}
    `}renderWatch(e,t){switch(e.state){case"watching":return t>0?o:i`<p>
          ${ar(e.since)?i`${r("opened.empty_since")} ${or(e.since)}`:r("opened.empty")}
        </p>`;case"behind":return g("warning",i`${r("opened.state.behind")}${ar(e.behind_since)?i` ${r("opened.since")} ${or(e.behind_since)}`:o}${e.error?i`<br /><small>${e.error}</small>`:o}`,r("opened.state.title"));case"unreadable":return g("error",i`${r("opened.state.unreadable")}${e.error?i`<br /><small>${e.error}</small>`:o}`,r("opened.state.title"));default:return g("info",r("opened.state.starting"),r("opened.state.title"))}}renderItem(e){return i`<section class="item">
      <p>
        <code>${e.entity_id}</code>${e.name?i` <strong>${e.name}</strong>`:o}
        ${e.new?i` <span class="new">${r("opened.new")}</span>`:o}
        ${e.area_name||e.area?i`<br /><small>${r("common.label.area")}: ${e.area_name||e.area}</small>`:o}
      </p>
      <ul>
        ${(e.openings??[]).map(t=>this.renderOpening(t))}
      </ul>
      <button ?disabled=${this.busy} @click=${()=>{this.acknowledge([e])}}>${r("opened.acknowledge")}</button>
    </section>`}renderOpening(e){let t=e.rules??[];return i`<li>
      ${this.clientLabel(e.client)} · ${r("common.label.profile")}: ${e.profile} · ${L(e.class)}:
      ${C(e.before)} → <strong>${C(e.now)}</strong>
      ${t.length>0?i`<br /><small>${r("opened.rules",{rules:t.join(", ")})}</small>`:o}
    </li>`}};customElements.define("airlock-opened",Et);function ts(n){switch(n){case"allowed":case"flagged":case"undecided":return r(`rules.written.state.${n}`)}return""}function ns(n){let e;return n.decision==="deny"?e=n.rules.length>0?r("written.denied",{rules:n.rules.join(", ")}):r("written.no_rule"):e=n.decision?ze(n.decision):"",n.place&&(e+=` ${r("written.at",{place:n.place})}`),e}function rs(n){let e=(n.view?.rows??[]).filter(t=>t.changed).map(t=>t.field);return e.length>0?r("written.changed_since_fields",{fields:e.join(", ")}):r("written.changed_since")}var Rt=class extends v{static properties={names:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},confirm:{state:!0},rulesHash:{attribute:!1},revision:{attribute:!1}};fetchList=e=>Y(e);constructor(){super(),this.names=new Map,this.failure="",this.message="",this.busy="",this.confirm="",this.rulesHash=void 0,this.revision=void 0}static styles=[y,Fe,q,f`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section.flagged {
      border-left: 4px solid var(--error-color);
      padding-left: var(--ha-space-3);
    }
    section.undecided {
      border-left: 4px solid var(--warning-color);
      padding-left: var(--ha-space-3);
    }
    .alert {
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
      margin: var(--ha-space-2) 0;
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    .top {
      margin-bottom: var(--ha-space-3);
    }
  `];connectedCallback(){super.connectedCallback(),K().then(e=>this.names=e)}updated(e){(e.has("rulesHash")&&e.get("rulesHash")!==void 0||e.has("revision")&&e.get("revision")!==void 0)&&this.load()}load(){this.renderRoot.querySelector("airlock-list")?.reload()}onAnswer(e){let t=e.detail.flagged;this.dispatchEvent(new CustomEvent("airlock-written-flagged",{detail:t,bubbles:!0,composed:!0}))}clientLabel(e,t){let s=t||this.names.get(e);return s?`${s} (${e})`:e}async undo(e){if(this.busy===""){if(this.confirm!==e){this.confirm=e;return}this.confirm="",this.busy=e;try{this.message=Ue(await He(e)),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t),this.busy="",this.load()}}}render(){let e=[{name:"state",label:r("list.facet.state")},{name:"kind",label:r("list.facet.kind")},{name:"client",label:r("common.label.application")}];return i`
      <div class="top">
        <button ?disabled=${this.busy!==""} @click=${()=>this.load()}>${r("written.load")}</button>
      </div>
      ${this.failure?g("error",this.failure):o}
      ${this.message?g("success",this.message):o}
      <p class="note">${r("written.note")}</p>
      <airlock-list
        view="written"
        route="activity/written"
        layout="chips"
        .empty=${r("written.empty")}
        .facets=${e}
        .fetch=${this.fetchList}
        .key=${t=>t.change}
        .renderItem=${t=>this.renderItem(t)}
        .facetLabel=${(t,s)=>t==="client"?this.clientLabel(s.value,s.name):t==="kind"?R(s.value):t==="state"?ts(s.value):""}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}renderItem(e){let t=e.object||e.key||"",s=e.view?.name_after||e.view?.name_before||"";return i`<section class=${e.state}>
      <p>
        <strong
          >${s&&t?r("written.title_named",{kind:R(e.kind),name:s,what:t}):r("written.title",{kind:R(e.kind),what:t})}</strong
        >
        — <span class=${e.state==="flagged"?"warn":""}>${r(`written.state.${e.state}`)}</span>
        ${e.state==="flagged"||e.state==="undecided"?i`<br />${ns(e)}`:o}
        ${e.state==="undecided"&&e.reason?i`<br /><small>${e.reason}</small>`:o}
        <br /><small
          ><span title=${x(e.time)}>${$(e.time)}</span> ·
          ${this.clientLabel(e.client,e.client_name)} · ${e.tool}</small
        >
      </p>
      ${e.object?o:i`<p class="note">${r("written.object_unknown")}</p>`}
      ${e.changed_since?i`<p class="warn">${rs(e)}</p>`:o}
      ${e.state==="allowed"&&e.entities.length>0?i`<ul>
            ${e.entities.map(a=>i`<li>
                  <code>${a.id}</code>${a.name?` (${a.name})`:""} ${a.use?je(a.use,a.id):""}
                  ${a.rules&&a.rules.length>0?i`<small>${a.rules.join(", ")}</small>`:o}
                </li>`)}
          </ul>`:o}
      ${e.view?i`<details>
            <summary>${r("written.details")}</summary>
            <div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${r("common.column.field")}</th>
                    <th>${r("written.column.written")}</th>
                    <th>${r("written.column.now")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${e.view.rows.map(a=>this.renderRow(a))}
                </tbody>
              </table>
            </div>
          </details>`:o}
      ${e.changed_since?o:We({id:e.change,what:Ie(e.kind,t,s),creation:e.creation,empties:e.undo_empties===!0,busy:this.busy,confirm:this.confirm,press:()=>{this.undo(e.change)},cancel:()=>this.confirm=""})}
    </section>`}renderRow(e){return i`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?i`<code>${e.before}</code>`:o}</td>
      <td>${e.in_after?i`<code>${e.after}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-written",Rt);var j={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},Je=n=>(...e)=>({_$litDirective$:n,values:e}),se=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,s){this._$Ct=e,this._$AM=t,this._$Ci=s}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:ss}=cn,lr=n=>n;var cr=n=>n.strings===void 0,dr=()=>document.createComment(""),ie=(n,e,t)=>{let s=n._$AA.parentNode,a=e===void 0?n._$AB:e._$AA;if(t===void 0){let l=s.insertBefore(dr(),a),d=s.insertBefore(dr(),a);t=new ss(l,d,n,n.options)}else{let l=t._$AB.nextSibling,d=t._$AM,c=d!==n;if(c){let h;t._$AQ?.(n),t._$AM=n,t._$AP!==void 0&&(h=n._$AU)!==d._$AU&&t._$AP(h)}if(l!==a||c){let h=t._$AA;for(;h!==l;){let b=lr(h).nextSibling;lr(s).insertBefore(h,a),h=b}}}return t},M=(n,e,t=n)=>(n._$AI(e,t),n),is={},Ke=(n,e=is)=>n._$AH=e,ur=n=>n._$AH,Ze=n=>{n._$AR(),n._$AA.remove()};var hr=(n,e,t)=>{let s=new Map;for(let a=e;a<=t;a++)s.set(n[a],a);return s},ve=Je(class extends se{constructor(n){if(super(n),n.type!==j.CHILD)throw Error("repeat() can only be used in text expressions")}dt(n,e,t){let s;t===void 0?t=e:e!==void 0&&(s=e);let a=[],l=[],d=0;for(let c of n)a[d]=s?s(c,d):d,l[d]=t(c,d),d++;return{values:l,keys:a}}render(n,e,t){return this.dt(n,e,t).values}update(n,[e,t,s]){let a=ur(n),{values:l,keys:d}=this.dt(e,t,s);if(!Array.isArray(a))return this.ut=d,l;let c=this.ut??=[],h=[],b,u,p=0,m=a.length-1,w=0,_=l.length-1;for(;p<=m&&w<=_;)if(a[p]===null)p++;else if(a[m]===null)m--;else if(c[p]===d[w])h[w]=M(a[p],l[w]),p++,w++;else if(c[m]===d[_])h[_]=M(a[m],l[_]),m--,_--;else if(c[p]===d[_])h[_]=M(a[p],l[_]),ie(n,h[_+1],a[p]),p++,_--;else if(c[m]===d[w])h[w]=M(a[m],l[w]),ie(n,a[p],a[m]),m--,w++;else if(b===void 0&&(b=hr(d,w,_),u=hr(c,p,m)),b.has(c[p]))if(b.has(c[m])){let N=u.get(d[w]),et=N!==void 0?a[N]:null;if(et===null){let Bt=ie(n,a[p]);M(Bt,l[w]),h[w]=Bt}else h[w]=M(et,l[w]),ie(n,a[p],et),a[N]=null;w++}else Ze(a[m]),m--;else Ze(a[p]),p++;for(;w<=_;){let N=ie(n,h[_+1]);M(N,l[w]),h[w++]=N}for(;p<=m;){let N=a[p++];N!==null&&Ze(N)}return this.ut=d,Ke(n,h),T}});var as=1e4;function os(n){return n<60?r("common.age.seconds",{s:n}):r("common.age.minutes",{m:Math.floor(n/60),s:n%60})}var Tt=class extends v{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=[y,f`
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
      margin-right: var(--ha-space-2);
    }
    .warn {
      color: var(--error-color);
    }
    .alert {
      margin-bottom: var(--ha-space-3);
    }
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
  `];connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},as)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([wn(),J()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=s.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let s=t?this.chosen[e]??"":"";this.press(e,async()=>(await kn(e,t,s),t?r("clients.done.approved",{profile:s}):r("clients.done.denied")))}revoke(e){this.press(e,async()=>(await Tn(e),r("clients.done.revoked")))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return i`
      ${this.error?g("error",this.error):o}
      ${this.failure?g("error",this.failure):o}
      ${this.message?g("success",this.message):o}
      ${this.waiting?this.renderWaiting(this.waiting):o}
      ${this.approved?this.renderApproved(this.approved):o}
    `}renderWaiting(e){return i`<h3>${r("clients.waiting.heading")}</h3>
      ${e.length===0?i`<p>${r("clients.waiting.empty")}</p>`:ve(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return i`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>${r("clients.label.identified_by")}</dt>
        <dd>${e.client_host}</dd>
        <dt>${r("clients.label.answer_to")}</dt>
        <dd>
          ${e.redirect_host}${e.loopback?i` <span class="warn">${r("clients.loopback")}</span>`:o}
        </dd>
        <dt>${r("common.label.waiting_since")}</dt>
        <dd>${os(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">${r("clients.note.approve_only")}</p>
      <label
        >${r("common.label.profile")}
        <select @change=${s=>this.onProfile(e.code,s)}>
          <option value="" ?selected=${t===""}>${r("clients.profile.choose")}</option>
          ${this.profiles.map(s=>i`<option value=${s} ?selected=${s===t}>${s}</option>`)}
        </select>
      </label>
      ${t!==""&&t!=="local"?i`<p class="note">${r("clients.note.remote")}</p>`:o}
      <button class="accent" ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?r("common.sending"):r("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>${r("common.deny")}</button>
    </section>`}renderApproved(e){return i`<h3>${r("clients.approved.heading")}</h3>
      ${e.length===0?i`<p>${r("clients.approved.empty")}</p>`:ve(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return i`<section>
      <dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>${r("common.label.profile")}</dt>
        <dd>${e.profile}</dd>
        <dt>${r("clients.label.approved")}</dt>
        <dd title=${x(e.created)}>${$(e.created)}</dd>
        <dt>${r("clients.label.last_used")}</dt>
        <dd title=${x(e.last_used)}>${$(e.last_used)}</dd>
      </dl>
      ${e.unopened?i`<p class="warn">${r("clients.unopened")}</p>`:o}
      ${this.confirm===e.grant?i`<p>${r("clients.revoke.confirm")}</p>
            <button class="danger" ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?r("common.sending"):r("clients.button.revoke")}
            </button>
            <button class="plain" ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`:i`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>${r("clients.button.revoke_access")}</button>`}
    </section>`}};customElements.define("airlock-clients",Tt);function Ct(n,e){return e&&e!==n?`${e} (${n})`:n}var ls=["area","domain",""],Lt=class extends v{static properties={clients:{state:!0},client:{state:!0},profile:{state:!0},klass:{state:!0},group:{state:!0},answer:{state:!0},explains:{state:!0},error:{state:!0}};fetchList=e=>Cn(e);constructor(){super(),this.clients=void 0,this.client="",this.profile="",this.klass="control",this.group="",this.answer=void 0,this.explains=new Map,this.error=""}static styles=[y,Me,q,f`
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
    label.control {
      display: grid;
      gap: var(--ha-space-1);
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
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
    .entity-row {
      display: grid;
      grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) minmax(8rem, auto);
      gap: var(--ha-space-1) var(--ha-space-3);
      align-items: baseline;
      font-size: var(--ha-font-size-s);
      padding: 0 var(--ha-space-1);
    }
    .entity-row > span {
      overflow-wrap: anywhere;
    }
    .entity-row code {
      display: block;
      color: var(--secondary-text-color);
    }
    .absent {
      color: var(--secondary-text-color);
    }
    .alert {
      margin-bottom: var(--ha-space-3);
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}async loadClients(){try{let e=await De();this.clients=e.clients??[],this.error="";let t=this.clients[0];t!==void 0&&this.client===""&&(this.client=t.id,this.profile=t.profile)}catch(e){this.clients=void 0,this.error=e instanceof Error?e.message:String(e)}}extra(){let e=new URLSearchParams({client:this.client,profile:this.profile,class:this.klass});return this.group!==""&&e.set("group",this.group),e}onAnswer(e){this.answer=e.detail}onChoice(e,t){let s=e.target.value;if(t==="client"){let a=this.clients?.[Number(s)];this.client=a?.id??"",this.profile=a?.profile??""}else t==="class"?this.klass=s:this.group=s;this.explains=new Map,this.answer=void 0}async loadExplain(e){let t=this.client,s=this.profile,a=()=>t===this.client&&s===this.profile;try{let l=await Ln(e,t,s);a()&&(this.explains=new Map(this.explains).set(e,l))}catch(l){a()&&(this.explains=new Map(this.explains).set(e,l instanceof Error?l.message:String(l)))}}render(){if(this.clients===void 0)return this.error?g("error",this.error):o;if(this.clients.length===0)return i`<p>${r("in_force.no_client")}</p>`;let e=[{name:"effect",label:r("in_force.facet.effect")},{name:"area",label:r("common.label.area")},{name:"floor",label:r("in_force.label.floor")},{name:"domain",label:r("in_force.label.domain")},{name:"label",label:r("in_force.label.labels")}];return i`
      <form @submit=${t=>t.preventDefault()}>
        <label class="control"
          >${r("common.label.application")}
          <select @change=${t=>this.onChoice(t,"client")}>
            ${this.clients.map((t,s)=>i`<option value=${s} ?selected=${t.id===this.client&&t.profile===this.profile}>
                  ${t.name||t.id} (${t.profile})
                </option>`)}
          </select>
        </label>
        <label class="control"
          >${r("in_force.label.class")}
          <select @change=${t=>this.onChoice(t,"class")}>
            ${gt.map(t=>i`<option value=${t} ?selected=${t===this.klass}>${L(t)}</option>`)}
          </select>
        </label>
        <label class="control"
          >${r("in_force.label.group")}
          <select @change=${t=>this.onChoice(t,"group")}>
            ${ls.map(t=>i`<option value=${t} ?selected=${t===this.group}>${r(`in_force.group.${t||"none"}`)}</option>`)}
          </select>
        </label>
      </form>
      ${this.answer?this.renderMeta(this.answer):o}
      <airlock-list
        view="in-force"
        route="access/in-force"
        layout="columns"
        .empty=${r("in_force.no_entity")}
        .facets=${e}
        .facetLabel=${(t,s)=>t==="effect"&&s.value?C(s.value):""}
        .extra=${this.extra()}
        .fetch=${this.fetchList}
        .key=${t=>t.entity_id}
        .renderItem=${t=>this.renderRow(t)}
        .renderDetail=${t=>this.renderDetail(t)}
        .onExpand=${t=>{this.loadExplain(t.entity_id)}}
        .groupOf=${this.group===""?void 0:t=>this.groupOf(t)}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}renderMeta(e){return i`<dl class="meta">
      <dt>${r("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
      <dt>${r("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${r("in_force.label.list_tools")}</dt>
      <dd>${ne(e.list_runs)}</dd>
    </dl>`}groupOf(e){return this.group==="domain"?e.domain:e.area?Ct(e.area,e.area_name):r("in_force.group.no_area")}renderRow(e){let t=e.classes[this.klass];return i`<div class="entity-row">
      <span>${e.name?i`${e.name}<code>${e.entity_id}</code>`:i`<code>${e.entity_id}</code>`}</span>
      <span>${e.area?Ct(e.area,e.area_name):i`<span class="absent">—</span>`}</span>
      <span>${t?ne(t):i`<span class="absent">—</span>`}</span>
    </div>`}renderDetail(e){let t=this.explains.get(e.entity_id);return t===void 0?i`<p>${r("in_force.loading")}</p>`:typeof t=="string"?g("error",t):this.renderExplain(t)}renderExplain(e){let t=e.target,s=a=>(a??[]).length>0?(a??[]).join(", "):"—";return i`<section>
      <dl class="meta">
        <dt>${r("in_force.label.in_registry")}</dt>
        <dd>${t.in_registry?r("in_force.yes"):r("in_force.no")}</dd>
        <dt>${r("in_force.label.devices")}</dt>
        <dd>${s(t.devices)}</dd>
        <dt>${r("common.label.area")}</dt>
        <dd>${t.area?Ct(t.area,t.area_name):"—"}</dd>
        <dt>${r("in_force.label.floor")}</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>${r("in_force.label.labels")}</dt>
        <dd>${s(t.labels)}</dd>
        <dt>${r("in_force.label.device_class")}</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>${r("in_force.label.integration")}</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>${r("in_force.label.entity_category")}</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${gt.map(a=>{let l=e.row.classes[a];if(l===void 0)return o;let d=e.matches[a]??[];return i`<h4>${L(a)}: ${ne(l)}</h4>
          ${d.length===0?i`<p class="absent">${r("in_force.no_rule")}</p>`:i`<ul>
                ${d.map(c=>i`<li><code>${c.rule}</code>: ${be(c.effect)}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",Lt);function Ge(n){return new URLSearchParams(n)}var Pt={announcements:"hide"},zt=class extends v{static properties={active:{type:Boolean},counts:{state:!0},latest:{state:!0},error:{state:!0}};request=0;constructor(){super(),this.active=!1,this.counts=void 0,this.latest=void 0,this.error=""}static styles=[y,f`
    :host {
      display: grid;
      gap: var(--ha-space-4);
    }
    .tiles {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(10rem, 1fr));
      gap: var(--ha-space-3);
    }
    a.tile {
      display: grid;
      gap: var(--ha-space-1);
      padding: var(--ha-space-3) var(--ha-space-4);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-card-border-radius);
      color: var(--primary-text-color);
      text-decoration: none;
    }
    a.tile:hover {
      border-color: var(--primary-color);
    }
    a.tile.warn {
      border-left: 4px solid var(--error-color);
    }
    .number {
      font-size: var(--ha-font-size-xl);
      font-weight: var(--ha-font-weight-medium);
    }
    .label,
    small {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    ul {
      list-style: none;
      margin: 0 0 var(--ha-space-3);
      padding: 0;
    }
    li {
      display: grid;
      grid-template-columns: 11rem minmax(0, 1fr) minmax(0, 1fr) auto;
      gap: var(--ha-space-3);
      padding: var(--ha-space-1) 0;
      border-bottom: 1px solid var(--divider-color);
      font-size: var(--ha-font-size-s);
    }
    li > span {
      overflow-wrap: anywhere;
    }
    @media (max-width: 560px) {
      li {
        grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
      }
    }
    .deny {
      color: var(--error-color);
    }
    a {
      color: var(--primary-color);
    }
  `];updated(e){e.has("active")&&this.active&&this.load()}async load(){let e=++this.request;try{let[t,s,a,l,d]=await Promise.all([X(),Y(Ge({limit:"1"})),ge(Ge({event:"tool_call",limit:"1",...Pt})),ge(Ge({limit:"5",...Pt})),ee()]);if(e!==this.request)return;let c=(a.facets?.decision??[]).find(h=>h.value==="deny")?.count??0;this.counts={waiting:(t.approvals??[]).length,flagged:s.flagged,written:s.total,calls:a.total,denied:c,rules:d.count},this.latest=l.items??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}render(){return i`
      ${this.error?g("error",this.error):o}
      ${this.counts?this.renderCounts(this.counts):o}
      <airlock-card .header=${r("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${r("overview.latest")}>
        ${this.latest?this.renderLatest(this.latest):o}
        <a href="#/activity/audit">${r("overview.to_activity")}</a>
      </airlock-card>
    `}renderCounts(e){let t=(s,a,l,d=!1)=>i`<a class="tile ${d?"warn":""}" href=${s}
        ><span class="number">${a}</span><span class="label">${l}</span></a
      >`;return i`<div class="tiles">
      ${t("#/approvals",e.waiting,k("overview.waiting",e.waiting),e.waiting>0)}
      ${t("#/activity/written?state=flagged",e.flagged,k("overview.flagged",e.flagged,{total:e.written}),e.flagged>0)}
      ${t(`#/activity/audit?${Ge({event:"tool_call",...Pt}).toString()}`,e.calls,k("overview.calls",e.calls))}
      ${t("#/activity/audit?event=tool_call&decision=deny",e.denied,k("overview.denied",e.denied))}
      ${t("#/rules",e.rules,k("overview.rules",e.rules))}
    </div>`}renderLatest(e){return e.length===0?i`<p>${r("audit.empty")}</p>`:i`<ul>
      ${e.map(t=>i`<li>
            <span title=${x(t.time)}>${$(t.time)}</span>
            <span>${Oe(t)}${t.client?i`<br /><small>${t.client}</small>`:o}</span>
            <span>${t.tool??""}</span>
            <span class=${t.decision==="deny"?"deny":""}>${t.decision?te(t.decision):""}</span>
          </li>`)}
    </ul>`}};customElements.define("airlock-overview",zt);function pr(n,e,t=50){let s=new URLSearchParams({kind:n,limit:String(t)});return e&&s.set("q",e),A(`api/v1/names?${s.toString()}`)}function gr(n,e){let t=new URLSearchParams({kind:n});for(let s of e)t.append("ids",s);return A(`api/v1/names?${t.toString()}`)}async function fr(){return(await ee()).classes}var ke=["entities","domains","devices","areas","floors","labels","device_classes","integrations","entity_categories","statistics"],Qe=["allow","ask","deny"],O=class extends Error{};function F(n){return typeof n=="object"&&n!==null&&!Array.isArray(n)}function Ye(n){let e;try{e=JSON.parse(n)}catch(s){throw new O(s instanceof Error?s.message:String(s))}if(!F(e))throw new O("the rule set is not an object");let t=e.rules??[];if(!Array.isArray(t)||!t.every(s=>F(s)))throw new O("rules is not a list of objects");return e.rules=t,{set:e,rules:t}}function br(n){return n.set.rules=n.rules,JSON.stringify(n.set,null,2)}function E(n,e){let t=n[e];return typeof t=="string"?t:""}function vr(n){let e=[];for(let t of["clients","subject","except"])t in n&&!F(n[t])&&e.push(t);return"classes"in n&&!Array.isArray(n.classes)&&e.push("classes"),e}function Nt(n,e){let t=n[e];return F(t)?t:void 0}function wr(n,e){if(e in n&&!F(n[e]))throw new O(`${e} is not an object; edit the rule as text`);let t=Nt(n,e);if(t)return t;let s={};return n[e]=s,s}function ye(n,e,t){let s=Nt(n,e)?.[t];return Array.isArray(s)?s.filter(a=>typeof a=="string"):[]}function kr(n,e,t,s){let a=wr(n,e),l=a[t],c=[...Array.isArray(l)?l.filter(h=>typeof h!="string"):[],...s];c.length===0?delete a[t]:a[t]=c}function $e(n,e){return Nt(n,e)?.all===!0}function yr(n,e,t){let s=wr(n,e);t?s.all=!0:delete s.all}function we(n){return typeof n=="string"?n===""?[]:[n]:Array.isArray(n)?n.filter(e=>typeof e=="string"):[]}function _e(n){let e=n.clients;if(F(e)){let t=we(e.client);if(t.length>0)return{kind:"client",clients:t};let s=we(e.profile);if(s.length>0)return{kind:"profile",profiles:s}}return{kind:"every"}}function mr(n){return n.length===1?n[0]:n}function $r(n,e){if("clients"in n&&!F(n.clients))throw new O("clients is not an object; edit the rule as text");if(e.kind==="client"&&e.clients.length===0||e.kind==="profile"&&e.profiles.length===0)throw new O("a rule names at least one client or profile");let t=n.clients,s=F(t)?t:{};delete s.client,delete s.profile,e.kind==="client"?s.client=mr(e.clients):e.kind==="profile"&&(s.profile=mr(e.profiles)),n.clients=s}function Z(n){let e=n.classes;return Array.isArray(e)?e.filter(t=>typeof t=="string"):[]}function _r(n,e){if("classes"in n&&!Array.isArray(n.classes))throw new O("classes is not a list; edit the rule as text");let t=n.classes,s=Array.isArray(t)?t.filter(a=>typeof a!="string"):[];n.classes=[...s,...e]}function xr(n,e){let t=new Set(n.rules.map(l=>E(l,"id"))),s=e.toLowerCase().normalize("NFKD").replace(/[^a-z0-9]+/g,"-").replace(/^-+|-+$/g,"")||"rule",a=s;for(let l=2;t.has(a);l++)a=`${s}-${l}`;return{id:a,name:e,enabled:!1,clients:{},subject:{},except:{},classes:[],effect:"deny"}}var Dt=Je(class extends se{constructor(n){if(super(n),n.type!==j.PROPERTY&&n.type!==j.ATTRIBUTE&&n.type!==j.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!cr(n))throw Error("`live` bindings can only contain a single expression")}render(n){return n}update(n,[e]){if(e===T||e===o)return e;let t=n.element,s=n.name;if(n.type===j.PROPERTY){if(e===t[s])return T}else if(n.type===j.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(s))return T}else if(n.type===j.ATTRIBUTE&&t.getAttribute(s)===e+"")return T;return Ke(n),e}});var Ht=class extends v{static properties={kind:{type:String},ids:{attribute:!1},label:{type:String},named:{state:!0},offered:{state:!0},query:{state:!0},failure:{state:!0}};timer;asked=0;constructor(){super(),this.kind="entities",this.ids=[],this.label="",this.named=new Map,this.offered=[],this.query="",this.failure=""}static styles=[y,f`
    :host {
      display: block;
    }
    .chips {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-1, 4px);
      margin-bottom: var(--ha-space-1, 4px);
    }
    /* A chosen name is a chip (controls.ts) that may wrap: a long name
       and its identifier must stay readable in the form's column. */
    .chip {
      height: auto;
      min-height: 32px;
      padding: 0 0 0 var(--ha-space-2, 8px);
      white-space: normal;
      max-width: 100%;
      overflow-wrap: anywhere;
    }
    .chip.unknown {
      border-color: var(--error-color);
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      color: var(--secondary-text-color);
      font-size: 12px;
    }
    /* The remove button is a small round icon inside the chip, its
       target kept at 32px. */
    .chip button {
      flex: none;
      width: 32px;
      min-height: 32px;
      padding: 0;
      border-radius: var(--ha-border-radius-pill);
      background-color: transparent;
      color: inherit;
    }
    .chip button:not(:disabled):hover {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    input {
      width: 100%;
    }
    ul {
      list-style: none;
      margin: 4px 0 0;
      padding: 0;
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-border-radius-md);
      max-height: 220px;
      overflow-y: auto;
    }
    /* An offer is a row of the list, not a button's pill: full width,
       square, the text's weight, a fill only under the pointer or focus. */
    li button {
      display: block;
      width: 100%;
      min-height: 0;
      text-align: left;
      border: 0;
      border-radius: 0;
      background-color: transparent;
      padding: 6px 8px;
      color: inherit;
      font: inherit;
    }
    ul li button:not(:disabled):hover,
    ul li button:focus {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .alert {
      margin-top: var(--ha-space-1, 4px);
    }
  `];offeredFor="";willUpdate(e){e.has("kind")&&e.get("kind")!==void 0&&(this.named=new Map,this.offered=[],this.offeredFor="",this.query="")}updated(e){(e.has("ids")||e.has("kind"))&&this.loadNamed()}disconnectedCallback(){super.disconnectedCallback(),clearTimeout(this.timer)}async loadNamed(){let e=this.ids.filter(t=>!this.named.has(t));if(e.length!==0)try{let t=await gr(this.kind,e),s=new Map(this.named);for(let a of t.items)s.set(a.id,a);this.named=s,this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}}type(e){this.query=e.target.value,clearTimeout(this.timer),this.timer=setTimeout(()=>{this.search()},250)}async search(){let e=++this.asked,t=this.query.trim();if(!t){this.offered=[];return}try{let s=await pr(this.kind,t,20);e===this.asked&&(this.offered=s.items.filter(a=>!this.ids.includes(a.id)),this.offeredFor=t,this.failure="")}catch(s){e===this.asked&&(this.failure=s instanceof Error?s.message:String(s))}}emit(e){this.dispatchEvent(new CustomEvent("ids-change",{detail:e}))}add(e){this.named=new Map(this.named).set(e.id,e),this.query="",this.offered=[],this.emit([...this.ids,e.id])}key(e){if(e.key!=="Enter")return;e.preventDefault();let t=this.offeredFor===this.query.trim()?this.offered[0]:void 0;if(t){this.add(t);return}let s=this.query.trim();s&&!this.ids.includes(s)&&(this.query="",this.emit([...this.ids,s]))}counts(){return this.kind!=="statistics"}amount(e){let t=k("rules.form.count",e.count);return e.series?`${t} · ${k("rules.form.series",e.series)}`:t}render(){return i`
      ${this.ids.length>0?i`<div class="chips">
            ${this.ids.map(e=>{let t=this.named.get(e),s=t!==void 0&&!t.known;return i`<span class="chip ${s?"unknown":""}">
                ${t?.name?i`${t.name} <span class="id">${e}</span>`:i`<span class="id">${e}</span>`}
                ${s?i`<small>${r("rules.form.unknown")}</small>`:t&&this.counts()?i`<small>${this.amount(t)}</small>`:o}
                <button
                  aria-label=${r("rules.form.remove",{id:e})}
                  @click=${()=>this.emit(this.ids.filter(a=>a!==e))}
                >
                  ×
                </button>
              </span>`})}
          </div>`:o}
      <input
        aria-label=${this.label}
        placeholder=${r("rules.form.search")}
        .value=${this.query}
        @input=${this.type}
        @keydown=${this.key}
        autocomplete="off"
      />
      ${this.offered.length>0?i`<ul>
            ${this.offered.map(e=>i`<li>
                  <button @click=${()=>this.add(e)}>
                    ${e.name||e.id} ${e.name?i`<span class="id">${e.id}</span>`:o}
                    ${this.counts()?i`· ${this.amount(e)}`:o}
                  </button>
                </li>`)}
          </ul>`:o}
      ${this.failure?g("error",this.failure):o}
    `}};customElements.define("airlock-name-picker",Ht);var jt={entities:"rules.form.list.entities",domains:"rules.form.list.domains",devices:"rules.form.list.devices",areas:"rules.form.list.areas",floors:"rules.form.list.floors",labels:"rules.form.list.labels",device_classes:"rules.form.list.device_classes",integrations:"rules.form.list.integrations",entity_categories:"rules.form.list.entity_categories",statistics:"rules.form.list.statistics"},Ot=class extends v{static properties={rule:{attribute:!1},classes:{attribute:!1},clients:{attribute:!1},adding:{state:!0},confirmRemove:{state:!0}};constructor(){super(),this.rule=void 0,this.classes=[],this.clients=[],this.adding={subject:[],except:[]},this.confirmRemove=!1}static styles=[y,f`
    :host {
      display: block;
    }
    fieldset {
      border: 0;
      margin: 0 0 var(--ha-space-3, 12px);
      padding: 0;
    }
    legend,
    label.title {
      display: block;
      font-size: var(--ha-font-size-s, 13px);
      color: var(--secondary-text-color);
      margin-bottom: 4px;
    }
    input[type="text"] {
      width: 100%;
    }
    /* One control of several parts: the buttons lose their own pill and
       fill, the group draws the outline, the pressed part the primary
       fill. */
    .seg {
      display: inline-flex;
      flex-wrap: wrap;
      border: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: var(--ha-border-radius-xl);
      overflow: hidden;
    }
    .seg button {
      border: 0;
      border-right: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: 0;
      background-color: transparent;
    }
    .seg button:last-child {
      border-right: 0;
    }
    /* Under the pointer a quiet fill, not the filled button's. */
    .seg button:not(:disabled):not([aria-pressed="true"]):hover {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .seg button[aria-pressed="true"] {
      color: var(--ha-color-on-primary-normal);
      background-color: var(--ha-color-fill-primary-normal-resting);
    }
    .seg button:disabled {
      color: var(--ha-color-on-disabled-quiet);
      background-color: transparent;
      cursor: not-allowed;
    }
    .list {
      margin-bottom: var(--ha-space-2, 8px);
    }
    .checks {
      display: flex;
      flex-wrap: wrap;
      gap: 4px 16px;
    }
    .checks label {
      display: inline-flex;
      gap: 6px;
      align-items: center;
    }
    .note {
      font-size: var(--ha-font-size-s, 13px);
      color: var(--secondary-text-color);
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      font-size: 12px;
      color: var(--secondary-text-color);
    }
    .stop {
      color: var(--error-color);
    }
  `];willUpdate(e){e.has("rule")&&(this.adding={subject:[],except:[]},this.confirmRemove=!1)}edited(){this.requestUpdate(),this.dispatchEvent(new CustomEvent("rule-edit"))}render(){let e=this.rule;if(!e)return i`<p class="note">${r("rules.form.none")}</p>`;let t=vr(e);return t.length>0?i`<p class="stop">${r("rules.form.malformed",{fields:t.join(", ")})}</p>`:i`
      <fieldset>
        <label class="title" for="name">${r("rules.form.name")}</label>
        <input
          id="name"
          type="text"
          .value=${E(e,"name")}
          @input=${s=>{e.name=s.target.value,this.edited()}}
        />
        <div class="note">${r("rules.form.id")} <span class="id">${E(e,"id")}</span></div>
      </fieldset>
      <fieldset>
        <label class="checks">
          <input
            type="checkbox"
            role="switch"
            .checked=${e.enabled===!0}
            @change=${s=>{e.enabled=s.target.checked,this.edited()}}
          />
          ${r("rules.form.enabled")}
        </label>
      </fieldset>
      ${this.renderWhom(e)} ${this.renderSelector(e,"subject")} ${this.renderSelector(e,"except")}
      ${this.renderClasses(e)} ${this.renderEffect(e)}
      <button
        class=${this.confirmRemove?"danger":""}
        @click=${()=>{if(!this.confirmRemove){this.confirmRemove=!0;return}this.confirmRemove=!1,this.dispatchEvent(new CustomEvent("rule-remove"))}}
      >
        ${this.confirmRemove?r("rules.form.remove_confirm"):r("rules.form.remove_rule")}
      </button>
    `}renderWhom(e){let t=_e(e),s=["local","remote"],a=[...new Map(this.clients.map(u=>[u.id,u.name])).entries()],l=new Set(this.clients.filter(u=>u.profile==="remote").map(u=>u.id)),d=t.kind==="profile"?t.profiles:[],c=t.kind==="client"?t.clients:[],h=(u,p,m)=>{if(m)return u.includes(p)?u:[...u,p];let w=u.filter(_=>_!==p);return w.length>0?w:u},b=(u,p)=>u.every(m=>m===p);return i`<fieldset>
      <legend>${r("rules.form.whom")}</legend>
      <div class="seg" role="group">
        <button aria-pressed=${t.kind==="every"} @click=${()=>this.setWhom({kind:"every"})}>
          ${r("rules.form.whom.every")}
        </button>
        <button
          aria-pressed=${t.kind==="profile"}
          @click=${()=>this.setWhom({kind:"profile",profiles:t.kind==="profile"?t.profiles:["local"]})}
        >
          ${r("rules.form.whom.profile")}
        </button>
        <button
          aria-pressed=${t.kind==="client"}
          ?disabled=${t.kind!=="client"&&a.length===0}
          @click=${()=>{let u=a[0]?.[0];t.kind!=="client"&&u!==void 0&&this.setWhom({kind:"client",clients:[u]})}}
        >
          ${r("rules.form.whom.client")}
        </button>
      </div>
      ${t.kind==="profile"?i`<div role="group" aria-label=${r("rules.form.whom.profile")}>
            ${[...new Set([...s,...d])].map(u=>i`<label class="checks"
                  ><input
                    type="checkbox"
                    .checked=${Dt(d.includes(u))}
                    ?disabled=${b(d,u)}
                    @change=${p=>this.setWhom({kind:"profile",profiles:h(d,u,p.target.checked)})}
                  />
                  ${u}</label
                >`)}
          </div>`:o}
      ${t.kind==="client"?i`<div role="group" aria-label=${r("rules.form.whom.client")}>
            ${[...c.filter(u=>!a.some(([p])=>p===u)).map(u=>[u,u]),...a].map(([u,p])=>i`<label class="checks"
                  ><input
                    type="checkbox"
                    .checked=${Dt(c.includes(u))}
                    ?disabled=${b(c,u)}
                    @change=${m=>this.setWhom({kind:"client",clients:h(c,u,m.target.checked)})}
                  />
                  ${p||u}${l.has(u)?i` <span class="note">${r("rules.form.whom.remote_grant")}</span>`:o}</label
                >`)}
          </div>`:o}
    </fieldset>`}setWhom(e){this.rule&&($r(this.rule,e),this.edited())}renderSelector(e,t){let s=ke.filter(d=>ye(e,t,d).length>0||this.adding[t].includes(d)),a=ke.filter(d=>!s.includes(d)),l=$e(e,t);return i`<fieldset>
      <legend>${t==="subject"?r("rules.form.subject"):r("rules.form.except")}</legend>
      <label class="checks">
        <input
          type="checkbox"
          .checked=${l}
          @change=${d=>{yr(e,t,d.target.checked),this.edited()}}
        />
        ${r("rules.form.all")}
      </label>
      ${ve(s,d=>d,d=>i`<div class="list">
          <label class="title">${r(jt[d])}</label>
          <airlock-name-picker
            .kind=${d}
            .ids=${ye(e,t,d)}
            .label=${r(jt[d])}
            @ids-change=${c=>{kr(e,t,d,c.detail),this.edited()}}
          ></airlock-name-picker>
        </div>`)}
      ${a.length>0?i`<select
            aria-label=${t==="subject"?r("rules.form.add_condition"):r("rules.form.add_exception")}
            @change=${d=>{let c=d.target,h=c.value;c.value="",h&&(this.adding={...this.adding,[t]:[...this.adding[t],h]})}}
          >
            <option value="">
              ${t==="subject"?r("rules.form.add_condition"):r("rules.form.add_exception")}
            </option>
            ${a.map(d=>i`<option value=${d}>${r(jt[d])}</option>`)}
          </select>`:o}
    </fieldset>`}renderClasses(e){let t=Z(e),s=[...this.classes.map(a=>a.class),...t.filter(a=>!this.classes.some(l=>l.class===a))];return i`<fieldset>
      <legend>${r("rules.form.classes")}</legend>
      <div class="checks">
        ${s.map(a=>i`<label>
            <input
              type="checkbox"
              .checked=${t.includes(a)}
              @change=${l=>{let d=l.target.checked;_r(e,d?[...t,a]:t.filter(c=>c!==a)),this.edited()}}
            />
            ${L(a)}
          </label>`)}
      </div>
      ${this.closedToRemote(e,t)?i`<p class="note">${r("rules.form.remote_closed")}</p>`:o}
    </fieldset>`}closedToRemote(e,t){let s=_e(e);return s.kind==="profile"&&s.profiles.includes("remote")&&t.some(a=>this.classes.find(l=>l.class===a)?.local_only??!1)}renderEffect(e){let t=E(e,"effect"),s=Z(e),a=l=>s.every(d=>this.classes.find(c=>c.class===d)?.effects.includes(l)??!0);return i`<fieldset>
      <legend>${r("rules.form.effect")}</legend>
      <div class="seg" role="group">
        ${Qe.map(l=>i`<button
            aria-pressed=${t===l}
            title=${a(l)?"":r("rules.form.effect_refused")}
            @click=${()=>{e.effect=l,this.edited()}}
          >
            ${C(l)}${a(l)?"":" *"}
          </button>`)}
      </div>
      ${a(t)?o:i`<div class="note stop">${r("rules.form.effect_refused")}</div>`}
      ${this.wholeRefused(e)?i`<div class="note stop">${r("rules.form.whole_refused")}</div>`:o}
    </fieldset>`}wholeRefused(e){if(!Z(e).some(l=>this.classes.find(d=>d.class===l)?.whole??!1))return!1;let s=e.except,a=typeof s=="object"&&s!==null&&Object.keys(s).length>0;return!$e(e,"subject")||a}};customElements.define("airlock-rule-form",Ot);var qt="Read everything";function G(n){return n instanceof Error?n.message:String(n)}function Xe(n){let e=we(n.clients.client),t=we(n.clients.profile),s=e.length>0?r(e.length>1?"rules.whom.clients":"rules.whom.client",{client:e.join(", ")}):t.length>0?r(t.length>1?"rules.whom.profiles":"rules.whom.profile",{profile:t.join(", ")}):r("rules.whom.every"),a=r("rules.summary",{name:n.name||n.id,effect:C(n.effect),classes:n.classes.map(L).join(", "),whom:s});return n.enabled?a:r("rules.summary.off",{summary:a})}function Sr(n,e){let t=`preset.${n.id}.${e}`;return P(t)?r(t):n[e]}function ds(n){return`rules.form.list.${n}`}var Mt=class extends v{static properties={set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0},mode:{state:!0},selected:{state:!0},search:{state:!0},effectShown:{state:!0},classShown:{state:!0},changedOnly:{state:!0},offered:{state:!0},clients:{state:!0}};wasDraft=!1;constructor(){super(),this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1,this.mode="form",this.selected="",this.search="",this.effectShown="",this.classShown="",this.changedOnly=!1,this.offered=[],this.clients=[]}static styles=[y,vt,f`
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
    textarea {
      width: 100%;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    pre {
      box-sizing: border-box;
      width: 100%;
      font-family: var(--ha-font-family-code, monospace);
      font-size: var(--ha-font-size-s);
      color: var(--primary-text-color);
      background: var(--secondary-background-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-border-radius-sm);
      padding: var(--ha-space-2);
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    button {
      margin: var(--ha-space-2) var(--ha-space-2) 0 0;
    }
    .alert {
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
      margin: var(--ha-space-2) 0;
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    .toolbar,
    .filters,
    .bar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--ha-space-2, 8px);
    }
    .grow {
      flex: 1;
    }
    .filters {
      margin: var(--ha-space-2, 8px) 0;
    }
    .filters input:not([type="checkbox"]) {
      flex: 1 1 220px;
      max-width: 360px;
    }
    .check {
      display: inline-flex;
      gap: 6px;
      align-items: center;
    }
    /* One control of two halves: the buttons lose their own pill and
       fill, the group draws the outline, the pressed half the primary
       fill. */
    .seg {
      display: inline-flex;
      border: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: var(--ha-border-radius-pill);
      overflow: hidden;
    }
    .seg button {
      border: 0;
      border-right: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: 0;
      margin: 0;
      background-color: transparent;
    }
    .seg button:last-child {
      border-right: 0;
    }
    /* Under the pointer a quiet fill, not the filled button's. */
    .seg button:not(:disabled):not([aria-pressed="true"]):hover {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .seg button[aria-pressed="true"] {
      color: var(--ha-color-on-primary-normal);
      background-color: var(--ha-color-fill-primary-normal-resting);
    }
    .split {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-4, 16px);
      align-items: flex-start;
    }
    .table {
      flex: 999 1 480px;
      min-width: 0;
    }
    .form {
      flex: 1 1 340px;
      max-width: 520px;
      border: 1px solid var(--divider-color);
      border-radius: 12px;
      padding: var(--ha-space-3, 12px);
    }
    tr.selected {
      background: var(--secondary-background-color);
    }
    tr.off {
      opacity: 0.65;
    }
    /* The rule's name opens it in the form: a link in the text, not a
       button's pill, also under the pointer. */
    button.link {
      display: inline;
      min-height: 0;
      border: 0;
      border-radius: 0;
      background: none;
      padding: 0;
      margin: 0;
      color: var(--primary-color);
      font: inherit;
      font-weight: var(--ha-font-weight-medium, 500);
      cursor: pointer;
      text-align: left;
    }
    button.link:not(:disabled):hover {
      background: none;
      text-decoration: underline;
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      font-size: 12px;
      color: var(--secondary-text-color);
    }
    .bar {
      position: sticky;
      bottom: 0;
      z-index: 1;
      margin-top: var(--ha-space-3, 12px);
      padding: var(--ha-space-2, 8px) var(--ha-space-3, 12px);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 12px;
      box-shadow: 0 -2px 8px rgb(0 0 0 / 8%);
    }
  `];connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets(),this.loadForm()}async loadForm(){try{this.offered=await fr(),this.clients=(await J()).clients}catch(e){this.error=G(e)}}updated(){let e=this.set!==void 0&&!this.set.broken&&this.draft!==this.set.text;e!==this.wasDraft&&(this.wasDraft=e,this.dispatchEvent(new CustomEvent("airlock-rules-draft",{detail:e,bubbles:!0,composed:!0})))}async load(e){try{let t=await ee();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=G(t)}}async loadPresets(){try{this.presets=(await Vn()).presets}catch(e){this.error=G(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await Wn(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=G(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply";return}this.busy=!0,this.confirm="";try{let t=await In(this.set.hash,this.checkedText,e.shown);this.message=k("rules.done.applied",t.count),this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=G(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||!this.set)){if(this.confirm!==e){this.confirm=e;return}this.busy=!0,this.confirm="";try{e==="accept"?(await Un(this.set.hash),this.message=r("rules.done.accepted")):(await Bn(),this.message=r("rules.done.reset",{name:qt})),this.failure="",this.changed()}catch(t){this.failure=G(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure=r("rules.preset.not_json");return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure=r("rules.preset.no_list");return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=r("rules.preset.added",{name:e.name})}render(){return i`
      ${this.error?g("error",this.error):o}
      ${this.failure?g("error",this.failure):o}
      ${this.message?g("success",this.message):o}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):o}
    `}renderBroken(e){return i`
      ${g("error",e.broken,r("rules.broken.title"))}
      ${e.acceptable?i`<p>${r("rules.broken.acceptable")}</p>
            <pre>${e.text}</pre>
            <button class=${this.confirm==="accept"?"danger":""} ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?r("rules.button.accept_confirm"):r("rules.button.accept")}
            </button>`:e.text?i`<p>${r("rules.broken.unusable")}</p>
              <pre>${e.text}</pre>`:o}
      <button class=${this.confirm==="reset"?"danger":""} ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?r("rules.button.reset_confirm",{name:qt}):r("rules.button.reset",{name:qt})}
      </button>
      ${this.confirm?i`<button class="plain" @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`:o}
    `}renderEditor(e){let t=this.draft!==e.text,s,a="";try{s=Ye(this.draft)}catch(d){a=G(d)}let l=this.mode==="form"&&s!==void 0;return i`
      <div class="toolbar">
        <p>${k("rules.in_force",e.count)}</p>
        <span class="grow"></span>
        <div class="seg" role="group" aria-label=${r("rules.mode.label")}>
          <button aria-pressed=${this.mode==="form"} @click=${()=>this.mode="form"}>${r("rules.mode.form")}</button>
          <button aria-pressed=${this.mode==="text"} @click=${()=>this.mode="text"}>${r("rules.mode.text")}</button>
        </div>
        ${s?i`<button @click=${()=>this.addRule()}>${r("rules.button.new")}</button>`:o}
      </div>
      ${this.mode==="form"&&a?g("error",r("rules.form.unreadable",{error:a})):o}
      ${l&&s?this.renderForm(e,s):this.renderText()}
      <div class="bar" role="region" aria-label=${r("rules.bar.label")}>
        ${t?i`<span class="chip dense draft">${r("rules.bar.draft")}</span>
              <span>${s?this.draftSummary(e,s):r("rules.bar.text_only")}</span>`:i`<span class="note">${r("rules.bar.none")}</span>`}
        <span class="grow"></span>
        <button class="plain" ?disabled=${this.busy||!t} @click=${()=>{this.load(!0)}}>${r("rules.button.discard")}</button>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>${r("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens?"danger":"accent"}
          ?disabled=${this.busy||!this.applicable()}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?r("rules.button.apply_confirm"):r("rules.button.apply")}
        </button>
        ${this.confirm?i`<button class="plain" @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`:o}
      </div>
      <p class="note">
        ${r("rules.note.apply")}
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):o} ${this.renderPresets()}
    `}renderText(){return i`<label for="draft" class="note">${r("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>`}inForceRules(e){let t=new Map;try{for(let s of Ye(e.text).rules)t.set(E(s,"id"),JSON.stringify(s))}catch{}return t}draftSummary(e,t){let s=this.inForceRules(e),a=new Set(t.rules.map(c=>E(c,"id"))),l=0;for(let c of t.rules)s.get(E(c,"id"))!==JSON.stringify(c)&&l++;let d=[...s.keys()].filter(c=>!a.has(c)).length;return k("rules.bar.summary",l,{removed:d})}rewrite(e){this.draft=br(e)+`
`,this.confirm=""}addRule(){let e;try{e=Ye(this.draft)}catch{return}let t=xr(e,r("rules.form.new_name"));e.rules.push(t),this.rewrite(e),this.selected=E(t,"id"),this.mode="form"}renderForm(e,t){let s=this.inForceRules(e),a=this.search.trim().toLowerCase(),l=t.rules.filter(c=>a&&!JSON.stringify(c).toLowerCase().includes(a)||this.effectShown&&E(c,"effect")!==this.effectShown||this.classShown&&!Z(c).includes(this.classShown)?!1:!this.changedOnly||s.get(E(c,"id"))!==JSON.stringify(c)),d=t.rules.find(c=>E(c,"id")===this.selected);return i`
      <div class="filters">
        <input
          aria-label=${r("rules.filter.search")}
          placeholder=${r("rules.filter.search")}
          .value=${this.search}
          @input=${c=>this.search=c.target.value}
        />
        <select aria-label=${r("rules.filter.effect")} @change=${c=>this.effectShown=c.target.value}>
          <option value="">${r("rules.filter.effect_all")}</option>
          ${Qe.map(c=>i`<option value=${c} ?selected=${this.effectShown===c}>${C(c)}</option>`)}
        </select>
        <select aria-label=${r("rules.filter.class")} @change=${c=>this.classShown=c.target.value}>
          <option value="">${r("rules.filter.class_all")}</option>
          ${this.offered.map(c=>i`<option value=${c.class} ?selected=${this.classShown===c.class}>${L(c.class)}</option>`)}
        </select>
        <label class="check">
          <input type="checkbox" .checked=${this.changedOnly} @change=${c=>this.changedOnly=c.target.checked} />
          ${r("rules.filter.changed")}
        </label>
        <span class="note">${k("rules.filter.count",t.rules.length,{shown:l.length})}</span>
      </div>
      <div class="split">
        <div class="scroll table">
          <table>
            <thead>
              <tr>
                <th>${r("rules.column.on")}</th>
                <th>${r("rules.column.rule")}</th>
                <th>${r("rules.column.selects")}</th>
                <th>${r("rules.column.classes")}</th>
                <th>${r("rules.column.effect")}</th>
              </tr>
            </thead>
            <tbody>
              ${l.map(c=>this.renderRuleRow(c,s,t))}
            </tbody>
          </table>
        </div>
        <div class="form">
          <airlock-rule-form
            .rule=${d}
            .classes=${this.offered}
            .clients=${this.clients}
            @rule-edit=${()=>this.rewrite(t)}
            @rule-remove=${()=>{t.rules=t.rules.filter(c=>c!==d),this.selected="",this.rewrite(t)}}
          ></airlock-rule-form>
        </div>
      </div>
    `}renderRuleRow(e,t,s){let a=E(e,"id"),l=t.get(a),d=l===void 0?r("rules.mark.added"):l!==JSON.stringify(e)?r("rules.mark.changed"):"",c=_e(e),h=c.kind==="client"?r(c.clients.length>1?"rules.whom.clients":"rules.whom.client",{client:c.clients.map(p=>this.clients.find(m=>m.id===p)?.name||p).join(", ")}):c.kind==="profile"?r(c.profiles.length>1?"rules.whom.profiles":"rules.whom.profile",{profile:c.profiles.join(", ")}):r("rules.whom.every"),b=p=>{let m=$e(e,p)?[r("rules.form.all")]:[];for(let w of ke){let _=ye(e,p,w);_.length>0&&m.push(`${r(ds(w))}: ${_.join(", ")}`)}return m.join(" · ")},u=b("except");return i`<tr class=${a===this.selected?"selected":e.enabled===!0?"":"off"} title=${a}>
      <td>
        <input
          type="checkbox"
          role="switch"
          aria-label=${`${r("rules.column.on")}: ${E(e,"name")||a}`}
          .checked=${e.enabled===!0}
          @change=${p=>{e.enabled=p.target.checked,this.rewrite(s)}}
        />
      </td>
      <td>
        <button class="link" @click=${()=>this.selected=a}>${E(e,"name")||a}</button>
        ${d?i`<span class="chip dense draft">${d}</span>`:o}
        <div class="id">${h}</div>
      </td>
      <td>${b("subject")||"—"}${u?i`<div class="note">${r("rules.column.except",{except:u})}</div>`:o}</td>
      <td>${Z(e).map(L).join(", ")}</td>
      <td>${be(E(e,"effect"))}</td>
    </tr>`}renderChecked(e){if(!e.valid)return g("error",r("rules.invalid",{error:e.error??""}));let t=e.rules,s=t.added.length+t.removed.length+t.changed.length===0;return i`
      <h3>${r("rules.checked.heading")}</h3>
      ${this.checkedText!==this.draft?g("error",r("rules.checked.edited")):o}
      ${e.stale?g("error",r("rules.checked.stale")):o}
      ${e.loosens?i`<p class="loosens">${r("rules.checked.loosens")}</p>`:o}
      ${s?i`<p>${r("rules.checked.none")}</p>`:o}
      ${t.added.length?i`<p>${r("rules.checked.added")}</p>
            <ul>
              ${t.added.map(a=>this.renderLine(Xe(a.rule),a.loosens))}
            </ul>`:o}
      ${t.removed.length?i`<p>${r("rules.checked.removed")}</p>
            <ul>
              ${t.removed.map(a=>this.renderLine(Xe(a.rule),a.loosens))}
            </ul>`:o}
      ${t.changed.length?i`<p>${r("rules.checked.changed")}</p>
            <ul>
              ${t.changed.map(a=>this.renderLine(`${Xe(a.before)} → ${Xe(a.after)}`,a.loosens))}
            </ul>`:o}
      ${this.renderEffects(e)} ${this.renderWritten(e)}
    `}renderWritten(e){return e.written_unread?i`<p class="note">${r("rules.written.unread",{reason:e.written_unread})}</p>`:e.written.length===0?i`<p class="note">${r("rules.written.none")}</p>`:i`<p>${r("rules.written.some")}</p>
      <ul>
        ${e.written.map(t=>this.renderWrittenLine(t))}
      </ul>`}renderWrittenLine(e){let t=e.object||e.key||"",s=e.state==="flagged"?"loosens":"";return e.state==="undecided"?i`<li>
        ${r("written.title",{kind:R(e.kind),what:t})}:
        ${r("rules.written.undecided",{reason:e.reason??""})}
        ${e.place?i`<br /><small>${r("written.at",{place:e.place})}</small>`:o}
        <br /><small>${e.client_name?`${e.client_name} (${e.client})`:e.client}</small>
      </li>`:i`<li>
      ${r("written.title",{kind:R(e.kind),what:t})}: ${r(`rules.written.state.${e.from}`)} →
      <span class=${s}>${r(`rules.written.state.${e.state}`)}</span>
      ${e.rules.length>0?i`<br /><small>${r("rules.written.rules",{rules:e.rules.join(", ")})}</small>`:o}
      ${e.place?i`<br /><small>${r("written.at",{place:e.place})}</small>`:o}
      ${e.reason?i`<br /><small>${e.reason}</small>`:o}
      <br /><small>${e.client_name?`${e.client_name} (${e.client})`:e.client}</small>
    </li>`}renderLine(e,t){return i`<li>${e}${t?i` <span class="loosens">${r("rules.checked.line_loosens")}</span>`:o}</li>`}renderEffects(e){return e.unread?i`<p class="note">${r("rules.effects.unread",{reason:e.unread})}</p>`:e.effects.length===0?i`<p class="note">${r("rules.effects.none")}</p>`:i`<p>${r("rules.effects.some")}</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>${r("common.label.application")}</th>
              <th>${r("rules.effects.column.class")}</th>
              <th>${r("rules.effects.column.from")}</th>
              <th>${r("rules.effects.column.to")}</th>
              <th>${r("rules.effects.column.entities")}</th>
            </tr>
          </thead>
          <tbody>
            ${e.effects.map(t=>this.renderEffect(t))}
          </tbody>
        </table>
      </div>
      <p class="note">${r("rules.effects.note")}</p>`}renderEffect(e){let t=e.count-e.examples.length;return i`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${L(e.class)}</td>
      <td>${C(e.from)}</td>
      <td class=${e.loosens?"loosens":""}>${C(e.to)}</td>
      <td>
        ${t>0?r("rules.effects.more",{count:e.count,examples:e.examples.join(", "),more:t}):`${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`}renderPresets(){return this.presets.length===0?o:i`<h3>${r("rules.presets.heading")}</h3>
      <p class="note">${r("rules.presets.note")}</p>
      ${this.presets.map(e=>i`<p>
            <strong>${Sr(e,"name")}</strong>: ${Sr(e,"description")}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>${r("rules.presets.add")}</button>
          </p>`)}`}};customElements.define("airlock-rules",Mt);var Ft=class extends v{static properties={state:{attribute:!1},revision:{attribute:!1},scope:{state:!0},numbers:{state:!0},apps:{state:!0},appsFailure:{state:!0},client:{state:!0},busy:{state:!0},confirm:{state:!0},failure:{state:!0},message:{state:!0},partly:{state:!0}};constructor(){super(),this.state=void 0,this.revision=0,this.apps=void 0,this.appsFailure="",this.scope={},this.numbers=void 0,this.client=void 0,this.busy=!1,this.confirm=!1,this.failure="",this.message="",this.partly=!1}static styles=[y,f`
      :host {
        display: block;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      .alert {
        margin-bottom: var(--ha-space-3);
      }
      .note,
      small {
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      form {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        gap: var(--ha-space-3);
        justify-items: start;
      }
      select {
        max-width: 100%;
      }
      airlock-changes {
        margin-bottom: var(--ha-space-3);
      }
      label.tick {
        display: flex;
        gap: var(--ha-space-2);
        align-items: flex-start;
      }
      label.field {
        display: grid;
        grid-template-columns: minmax(0, auto);
        max-width: 100%;
        gap: var(--ha-space-1);
      }
      .within {
        margin-inline-start: var(--ha-space-6);
      }
      details {
        max-width: 100%;
      }
      details[open] > * + * {
        margin-top: var(--ha-space-2);
      }
      .row {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-3);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-2) var(--ha-space-4);
        margin: 0 0 var(--ha-space-3);
      }
      dt {
        color: var(--secondary-text-color);
      }
      dd {
        margin: 0;
        overflow-wrap: anywhere;
      }
    `];reads=0;again=!1;willUpdate(e){if(!e.has("state"))return;let t=e.get("state"),s=l=>l?.open?.id??l?.review?.id;s(t)!==s(this.state)&&(this.confirm=!1);let a=t?.open?.used.writes!==this.state?.open?.used.writes;(a||this.again)&&this.reads++,this.again=a}async loadApps(){if(this.apps===void 0)try{this.apps=(await An()).apps,this.appsFailure=""}catch(e){this.appsFailure=e instanceof Error?e.message:String(e)}}async press(e){if(!this.busy){this.busy=!0,this.confirm=!1,this.partly=!1;try{this.message=await e(),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,this.dispatchEvent(new CustomEvent("airlock-session-changed",{bubbles:!0,composed:!0}))}}}open(e,t,s){e.preventDefault(),this.press(async()=>(await xn(t,this.scope,s),this.scope={},this.numbers=void 0,this.client=void 0,""))}undoAll(e){if(!this.confirm){this.confirm=!0;return}this.press(async()=>{let t=await En(e);return this.partly=t.left>0||t.differs>0,this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0})),[k("session.undone",t.undone),...t.differs>0?[k("session.undone_differs",t.differs)]:[],...t.left>0?[k("session.undone_left",t.left)]:[]].join(" ")})}render(){let e=this.state;return i`${this.failure?g("error",this.failure):o}
    ${this.message?g(this.partly?"warning":"success",this.message):o}
    ${e===void 0?o:e.open?this.renderOpen(e.open):e.review?this.renderReview(e.review):this.renderForm(e)}`}renderForm(e){if(e.clients.length===0)return i`<p>${r("session.about")}</p>
        <p class="note">${r("session.no_client")}</p>`;let t=this.client??(e.clients.length===1?e.clients[0]?.id:void 0),s=e.clients.find(u=>u.id===t)?.id??"",a=this.numbers??e.defaults,l=this.scope.apps??[],d=u=>i`<label class="tick">
      <input
        type="checkbox"
        .checked=${this.scope[u]??!1}
        @change=${p=>{this.client=s;let m=p.target.checked;this.scope={...this.scope,[u]:m,...u==="acting"&&!m?{existing:!1}:{}}}}
      />
      <span>${r(`session.scope.${u}`)}<br /><small>${r(`session.scope.${u}.about`)}</small></span>
    </label>`,c=u=>i`<label class="tick">
      <input
        type="checkbox"
        .checked=${l.includes(u.slug)}
        @change=${p=>{this.client=s;let m=l.filter(w=>w!==u.slug);this.scope={...this.scope,apps:p.target.checked?[...m,u.slug]:m}}}
      />
      <span>${u.name?i`${u.name} <small>${u.slug}</small>`:u.slug}</span>
    </label>`,h=Object.values(this.scope).some(u=>Array.isArray(u)?u.length>0:u),b=u=>i`<label class="field">
      ${r(`session.label.${u}`,{max:e.maxima[u]})}
      <input
        type="number"
        required
        min=${u==="minutes"||u==="writes"?"1":"0"}
        max=${e.maxima[u]}
        .value=${String(a[u])}
        @input=${p=>this.numbers={...a,[u]:Math.trunc(p.target.valueAsNumber||0)}}
      />
    </label>`;return i`<p>${r("session.about")}</p>
      <form @submit=${u=>this.open(u,s,a)}>
        <label class="field">
          ${r("common.label.application")}
          <select @change=${u=>this.client=u.target.value}>
            ${s===""?i`<option value="" selected>${r("session.choose")}</option>`:o}
            ${e.clients.map(u=>i`<option value=${u.id} ?selected=${u.id===s}>${u.name?`${u.name} (${u.id})`:u.id}</option>`)}
          </select>
        </label>
        ${d("registries")} ${d("dashboards")} ${d("acting")}
        ${this.scope.acting?i`<div class="within">${d("existing")}</div>`:o}
        ${d("backup")} ${d("control")}
        <details @toggle=${u=>{u.target.open&&this.loadApps()}}>
          <summary>${k("session.scope.apps",l.length)}</summary>
          <small>${r("session.scope.apps.about")}</small>
          ${this.appsFailure?g("error",this.appsFailure):o}
          ${this.apps?.length===0?i`<p class="note">${r("session.no_apps")}</p>`:this.apps?.map(c)}
        </details>
        <div class="row">
          ${b("minutes")} ${b("writes")} ${this.scope.acting?b("automations"):o} ${this.scope.existing?b("existing"):o}
        </div>
        <p class="note">${r("session.still_asks")}</p>
        <button class="accent" type="submit" ?disabled=${this.busy||s===""||!h}>${r("session.button.open")}</button>
      </form>`}renderOpen(e){return i`<dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${bt(e)}</dd>
        <dt>${r("session.label.scope")}</dt>
        <dd>${fe(e.scope)}</dd>
        <dt>${r("session.label.opened")}</dt>
        <dd title=${x(e.opened)}>${$(e.opened)}</dd>
        <dt>${r("session.label.until")}</dt>
        <dd title=${x(e.until)}>${$(e.until)}<br /><small>${k("session.idle",Math.ceil(e.idle_left_seconds/60))}</small></dd>
        <dt>${r("session.label.used")}</dt>
        <dd>${r("session.used_of",{used:e.used.writes,writes:e.numbers.writes})}${this.renderUsed(e.scope,e.used,e.numbers)}</dd>
      </dl>
      <p><button class="danger" ?disabled=${this.busy} @click=${()=>{this.press(async()=>(await pe("end",e.id),""))}}>${r("session.button.end")}</button></p>
      <p class="note">${r("session.changes")}</p>
      <airlock-changes .session=${e.id} .revision=${this.revision+this.reads}></airlock-changes>`}renderUsed(e,t,s){return i`${e.acting?i`<br /><small>${r("session.used.automations",{used:t.automations,max:s.automations})}</small>`:o}
    ${e.existing?i`<br /><small>${r("session.used.existing",{used:t.existing,max:s.existing})}</small>`:o}`}renderReview(e){return i`<p>${r("session.review.about")}</p>
      <dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${bt(e)}</dd>
        <dt>${r("session.label.scope")}</dt>
        <dd>${fe(e.scope)}</dd>
        <dt>${r("session.label.opened")}</dt>
        <dd title=${x(e.opened)}>${$(e.opened)}</dd>
        <dt>${r("session.label.ended")}</dt>
        <dd title=${x(e.ended)}>${$(e.ended)}<br /><small>${Yn(e.reason)}</small></dd>
        ${e.used===void 0?o:i`<dt>${r("session.label.used")}</dt>
              <dd>${e.used.writes}</dd>`}
        ${e.used?.refused?i`<dt>${r("session.label.refused")}</dt>
              <dd>${e.used.refused}</dd>`:o}
      </dl>
      <airlock-changes .session=${e.id} .revision=${this.revision}></airlock-changes>
      ${this.confirm?g("warning",r("session.undo_confirm")):o}
      <div class="row">
        <button class="accent" ?disabled=${this.busy} @click=${()=>{this.press(async()=>(await pe("acknowledge",e.id),r("session.acknowledged")))}}>
          ${r("session.button.acknowledge")}
        </button>
        <button class="danger" ?disabled=${this.busy} @click=${()=>this.undoAll(e.id)}>
          ${this.busy?r("session.button.busy"):this.confirm?r("session.button.undo_confirm"):r("session.button.undo")}
        </button>
        ${this.confirm?i`<button class="plain" @click=${()=>this.confirm=!1}>${r("common.cancel")}</button>`:o}
      </div>`}};customElements.define("airlock-session",Ft);var Er={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function cs(n){let e={};if(typeof n=="object"&&n!==null){let t=n,s=Array.isArray(t.required)?t.required.filter(a=>typeof a=="string"):[];for(let a of s){let l=t.properties?.[a]?.type;e[a]=typeof l=="string"&&l in Er?Er[l]:null}}return JSON.stringify(e,null,2)}var Wt=class extends v{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},profile:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.profile="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[y,Me,f`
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
      textarea {
        min-height: 6em;
        resize: vertical;
      }
      form > button {
        justify-self: start;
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
        margin-bottom: var(--ha-space-3);
      }
      .halted {
        color: var(--error-color);
        font-weight: var(--ha-font-weight-medium);
      }
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([De(),Pn()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=s.tools??[],this.client=this.clients[0]?.id??"",this.profile=this.clients[0]?.profile??"";let a=this.tools[0];a!==void 0&&this.selectTool(a),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}drop(){this.request++,this.answer=void 0,this.loading=!1}selectTool(e){this.tool=e.name,this.args=cs(e.input_schema),this.drop()}onClient(e){let t=this.clients?.[Number(e.target.value)];this.client=t?.id??"",this.profile=t?.profile??"",this.drop()}onTool(e){let t=e.target.value,s=this.tools?.find(a=>a.name===t);s!==void 0&&this.selectTool(s)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let s;try{s=JSON.parse(this.args)}catch{this.error=r("what_if.not_json");return}this.loading=!0;try{let a=await zn(this.client,this.profile,this.tool,s);if(t!==this.request)return;this.answer=a,this.error=""}catch(a){t===this.request&&this.fail(a)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?g("error",this.error):o:this.clients.length===0?i`<p>${r("what_if.no_client")}</p>`:i`
      <p>${r("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${r("common.label.application")}
            <select @change=${this.onClient}>
              ${this.clients.map((e,t)=>i`<option value=${t} ?selected=${e.id===this.client&&e.profile===this.profile}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >${r("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(e=>i`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >${r("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="accent" type="submit">${r("what_if.button.foresee")}</button>
      </form>
      ${this.error?g("error",this.error):o}
      ${this.loading?i`<p>${r("what_if.asking")}</p>`:o} ${this.answer?this.renderAnswer(this.answer):o}
    `}renderAnswer(e){let t;return e.refusal?t=r("what_if.outcome.refused"):e.filtered?t=r("what_if.outcome.filtered"):e.in_session?t=r("what_if.outcome.in_session"):e.needs_approval?t=r("what_if.outcome.approval"):t=r("what_if.outcome.runs"),i`<dl>
      ${e.halted?i`<dt>${r("what_if.label.kill_switch")}</dt>
            <dd class="halted">${r("what_if.halted")}</dd>`:o}
      <dt>${r("what_if.label.decision")}</dt>
      <dd>${ne(e)}</dd>
      <dt>${r("what_if.label.outcome")}</dt>
      <dd>${t}</dd>
      ${e.refusal?i`<dt>${r("what_if.label.record")}</dt>
            <dd><code>${e.refusal}</code></dd>`:o}
      ${e.object?i`<dt>${r("what_if.label.changes")}</dt>
            <dd><code>${e.object}</code></dd>`:o}
      <dt>${r("common.label.tool")}</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class?L(e.tool.class):"—"})</dd>
      <dt>${r("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${r("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",Wt);var It=["overview","approvals","activity","rules","access","applications","settings"],Rr={activity:["audit","changes","written"],access:["in-force","what-if"]};function us(){let[n]=re(),[e="",t=""]=n.split("/"),s=It.includes(e)?e:"overview",a=Rr[s],l=a===void 0?"":a.includes(t)?t:a[0]??"";return{area:s,tab:l}}var hs=1e4,Ut=class extends v{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0},language:{state:!0},appearance:{state:!0},languageFailure:{state:!0},revision:{state:!0},flagged:{state:!0},waiting:{state:!0},draft:{state:!0},session:{state:!0},area:{state:!0},tab:{state:!0}};visited=new Set;sessionReads=0;timer;onHash=()=>this.follow();constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1,this.language=void 0,this.appearance=void 0,this.languageFailure="",this.revision=0,this.flagged=0,this.waiting=0,this.draft=!1,this.session=void 0,this.area="overview",this.tab=""}static styles=[y,f`
      :host {
        display: block;
        min-height: 100vh;
        box-sizing: border-box;
        background: var(--primary-background-color);
        color: var(--primary-text-color);
        font-family: var(--ha-font-family-body);
        font-size: var(--ha-font-size-m);
      }
      header {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-2) var(--ha-space-4);
        align-items: center;
        padding: var(--ha-space-3) var(--ha-space-4);
        background: var(--card-background-color);
        border-bottom: 1px solid var(--divider-color);
      }
      header .name {
        font-size: var(--ha-font-size-l);
        font-weight: var(--ha-font-weight-medium);
      }
      header .spacer {
        flex: 1;
      }
      .layout {
        display: grid;
        grid-template-columns: 12rem minmax(0, 1fr);
        min-height: calc(100vh - 4rem);
      }
      nav {
        display: flex;
        flex-direction: column;
        gap: 2px;
        padding: var(--ha-space-3) var(--ha-space-2);
        border-right: 1px solid var(--divider-color);
      }
      nav a {
        display: flex;
        align-items: center;
        gap: var(--ha-space-2);
        padding: var(--ha-space-2) var(--ha-space-3);
        border-radius: 8px;
        color: var(--primary-text-color);
        text-decoration: none;
      }
      nav a:hover {
        background: var(--secondary-background-color);
      }
      nav a[aria-current="page"] {
        background: var(--secondary-background-color);
        color: var(--primary-color);
        font-weight: var(--ha-font-weight-medium);
      }
      .badge {
        margin-left: auto;
        min-width: 1.25rem;
        padding: 0 var(--ha-space-1);
        border-radius: 10px;
        background: var(--primary-color);
        color: var(--ha-color-on-primary-loud);
        font-size: var(--ha-font-size-s);
        text-align: center;
      }
      .badge.warn {
        background: var(--error-color);
      }
      .badge.draft {
        background: var(--warning-color);
        color: var(--ha-color-neutral-05);
      }
      @media (max-width: 720px) {
        .layout {
          grid-template-columns: minmax(0, 1fr);
        }
        nav {
          flex-direction: row;
          flex-wrap: wrap;
          border-right: none;
          border-bottom: 1px solid var(--divider-color);
        }
      }
      main {
        padding: var(--ha-space-4);
        min-width: 0;
      }
      main > section {
        max-width: 1100px;
        margin: 0 auto;
        display: grid;
        gap: var(--ha-space-4);
      }
      [hidden] {
        display: none !important;
      }
      h2 {
        margin: 0;
        font-size: var(--ha-font-size-xl);
        font-weight: 400;
      }
      /* frontend ha-tab-group.ts:228-239 and ha-tab-group-tab.ts:11-31 at
         baa067c: a 2px divider track, the active tab in the primary colour
         with a 2px indicator on the track, the others at 0.8 opacity. */
      .tabs {
        display: flex;
        flex-wrap: wrap;
        border-bottom: 2px solid var(--divider-color);
      }
      .tabs a {
        padding: var(--ha-space-3) var(--ha-space-4);
        margin-bottom: -2px;
        color: inherit;
        opacity: 0.8;
        font-size: var(--ha-font-size-m);
        text-decoration: none;
        border-bottom: 2px solid transparent;
      }
      @media (hover: hover) {
        .tabs a:hover {
          color: var(--primary-color);
        }
      }
      .tabs a[aria-current="page"] {
        opacity: 1;
        color: var(--primary-color);
        border-bottom-color: var(--primary-color);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-2) var(--ha-space-4);
        align-items: center;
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
      .next {
        margin-top: var(--ha-space-4);
      }
      .switch {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-2);
      }
    `];connectedCallback(){super.connectedCallback(),window.addEventListener("hashchange",this.onHash),this.follow(),this.load(),this.loadLanguage(),this.loadCounts(),this.loadSession(),this.timer=window.setInterval(()=>{this.loadWaiting(),this.loadSession()},hs)}disconnectedCallback(){super.disconnectedCallback(),window.removeEventListener("hashchange",this.onHash),window.clearInterval(this.timer),this.timer=void 0}follow(){let{area:e,tab:t}=us(),[s,a]=re(),l=t===""?e:`${e}/${t}`;s!==l&&history.replaceState(null,"",`#/${l}${a?`?${a}`:""}`),this.area=e,this.tab=t,this.visited.add(e),t!==""&&this.visited.add(`${e}/${t}`)}async loadLanguage(){try{let e=await Rn();this.language=e.language,this.appearance=e.appearance,this.languageFailure=""}catch(e){this.languageFailure=e instanceof Error?e.message:String(e)}}async setLanguage(e){try{await ft({language:e.value}),location.reload()}catch(t){e.value=this.language??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async setAppearance(e){try{let t=await ft({appearance:e.value});this.appearance=t.appearance,t.appearance===""?delete document.documentElement.dataset.appearance:document.documentElement.dataset.appearance=t.appearance,this.languageFailure=""}catch(t){e.value=this.appearance??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async load(){try{let e=this.status?.rules_hash;this.status=await vn(),this.error="",e!==void 0&&e!==this.status.rules_hash&&this.loadFlagged()}catch(e){this.error=e instanceof Error?e.message:String(e)}}async loadCounts(){await Promise.all([this.loadWaiting(),this.loadFlagged()])}async loadWaiting(){try{this.waiting=((await X()).approvals??[]).length}catch{}}async loadSession(){let e=++this.sessionReads;try{let t=await _n();e===this.sessionReads&&(this.session=t)}catch(t){this.session===void 0&&(this.error=t instanceof Error?t.message:String(t))}}async endSession(e){if(!this.busy){this.busy=!0;try{await pe("end",e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.loadSession()}}}renderSession(){let e=this.session?.open;return e!==void 0?g("warning",i`${r("session.bar",{application:e.client_name||e.client,scope:fe(e.scope),minutes:Math.ceil(e.left_seconds/60),writes:e.numbers.writes-e.used.writes})}
          <a href="#/approvals">${r("session.bar.link")}</a>
          <button class="danger s" ?disabled=${this.busy} @click=${()=>{this.endSession(e.id)}}>${r("session.button.end")}</button>`,r("session.bar.title")):this.session?.review&&this.area!=="approvals"?g("warning",i`${r("session.bar.review")} <a href="#/approvals">${r("session.bar.link")}</a>`):o}async loadFlagged(){try{this.flagged=(await Y(new URLSearchParams({limit:"1"}))).flagged}catch{}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await $n(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await Promise.all([this.load(),this.loadSession()])}}}async acknowledgeRestore(e){if(!this.busy){this.busy=!0;try{await yn(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}renderRestored(e){let t=e.restored;return t?g("warning",i`${r(t.log_begun?"app.restored.log_begun":"app.restored.text",{time:$(t.at)})}
            <button ?disabled=${this.busy} @click=${()=>this.acknowledgeRestore(t.record)}>${r("app.restored.acknowledge")}</button>`):o}render(){return i`${this.renderHeader()}
      <div
        class="layout"
        @airlock-rules-changed=${()=>{Promise.all([this.load(),this.loadSession()])}}
        @airlock-session-changed=${()=>{this.loadSession()}}
        @airlock-rules-draft=${e=>this.draft=e.detail}
        @airlock-changes-changed=${()=>this.revision++}
        @airlock-written-flagged=${e=>this.flagged=e.detail}
      >
        ${this.renderNav()}
        <main>
          <section>
            ${this.error?g("error",this.error):o}
            ${this.renderSession()} ${this.status?this.renderNotices(this.status):o}
            ${It.map(e=>this.visited.has(e)?i`<div ?hidden=${e!==this.area}>${this.renderArea(e)}</div>`:o)}
          </section>
        </main>
      </div>`}renderHeader(){let e=this.status;return i`<header>
      <span class="name">ha-airlock</span>
      ${e?i`${e.halted?i`<span class="halted">${r("app.state.halted")}</span>`:i`<span class="running">${r("app.state.running")}</span>`}
            <span class="spacer"></span>
            <span class="switch">${this.renderSwitch(e.halted)}</span>
            ${this.failure?g("error",this.failure):o}`:o}
    </header>`}renderNav(){let e={overview:"nav.overview",approvals:"nav.approvals",activity:"nav.activity",rules:"nav.rules",access:"nav.access",applications:"nav.applications",settings:"nav.settings"},t=s=>s==="approvals"&&this.waiting>0?i`<span class="badge warn">${this.waiting}</span>`:s==="activity"&&this.flagged>0?i`<span class="badge warn" title=${r("written.flagged_count",{count:this.flagged})}>${this.flagged}</span>`:s==="rules"&&this.draft?i`<span class="badge draft">${r("nav.badge.draft")}</span>`:o;return i`<nav aria-label=${r("nav.label")}>
      ${It.map(s=>i`<a href="#/${s}" aria-current=${s===this.area?"page":"false"}>${r(e[s])}${t(s)}</a>`)}
    </nav>`}renderNotices(e){return i`${this.renderRestored(e)}${e.notices.map(t=>g("warning",mn(t)))}
    ${this.flagged>0?g("warning",i`${k("app.notice.flagged",this.flagged)}
            <a href="#/activity/written?state=flagged">${r("app.notice.flagged_link")}</a>`):o}`}tabbed(e,t,s){let a=Rr[e]??[];return i`<div class="tabs">
        ${a.map(l=>i`<a href="#/${e}/${l}" aria-current=${this.area===e&&l===this.tab?"page":"false"}
              >${r(t[l])}${e==="activity"&&l==="written"&&this.flagged>0?i` <span class="badge warn">${this.flagged}</span>`:o}</a
            >`)}
      </div>
      ${a.map(l=>this.visited.has(`${e}/${l}`)?i`<div ?hidden=${l!==this.tab}>${s(l)}</div>`:o)}`}renderArea(e){switch(e){case"overview":return i`<h2>${r("nav.overview")}</h2>
          <airlock-overview .active=${this.area==="overview"}></airlock-overview>`;case"approvals":return i`<h2>${r("app.card.approvals")}</h2>
          <airlock-card><airlock-approvals></airlock-approvals></airlock-card>
          <airlock-card class="next" header=${r("session.title")}
            ><airlock-session .state=${this.session} .revision=${this.revision}></airlock-session
          ></airlock-card>`;case"activity":return i`<h2>${r("nav.activity")}</h2>
          ${this.tabbed(e,{audit:"app.card.audit",changes:"app.card.changes",written:"app.card.written"},t=>{switch(t){case"audit":return i`<airlock-card><airlock-audit></airlock-audit></airlock-card>`;case"changes":return i`<airlock-card><airlock-changes .revision=${this.revision}></airlock-changes></airlock-card>`;default:return i`<airlock-card
                    ><airlock-opened
                      .rulesHash=${this.status?.rules_hash}
                      .pending=${this.status?.watch?.pending}
                    ></airlock-opened></airlock-card
                  ><airlock-card
                  ><airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}></airlock-written
                ></airlock-card>`}})}`;case"rules":return i`<h2>${r("nav.rules")}</h2>
          <airlock-card><airlock-rules></airlock-rules></airlock-card>`;case"access":return i`<h2>${r("nav.access")}</h2>
          ${this.tabbed(e,{"in-force":"app.card.in_force","what-if":"app.card.what_if"},t=>t==="in-force"?i`<airlock-card><airlock-in-force></airlock-in-force></airlock-card>`:i`<airlock-card><airlock-what-if></airlock-what-if></airlock-card>`)}`;case"applications":return i`<h2>${r("app.card.clients")}</h2>
          <airlock-card><airlock-clients></airlock-clients></airlock-card>`;case"settings":return i`<h2>${r("nav.settings")}</h2>
          ${this.status?this.renderStatus(this.status):o}`}}renderStatus(e){return i`<airlock-card header="ha-airlock">
      <dl>
        <dt>${r("app.label.state")}</dt>
        <dd>
          ${e.halted?i`<span class="halted">${r("app.state.halted")}</span>`:i`<span class="running">${r("app.state.running")}</span>`}
        </dd>
        <dt>${r("app.label.version")}</dt>
        <dd>${e.version}</dd>
        <dt>${r("app.label.rules_checksum")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?i`<dt>${r("app.label.rules_broken")}</dt>
              <dd class="halted">${e.rules_broken}</dd>`:o}
        <dt>${r("app.label.confinement")}</dt>
        <dd>
          ${e.confinement?.enforced?i`<code>${e.confinement.label}</code>`:i`<span class="halted">${e.confinement?.label||r("app.confinement.unknown")}</span>`}
        </dd>
        <dt>${r("app.label.page")}</dt>
        <dd><code>${e.bundle_hash}</code></dd>
        <dt>${r("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
        <dt>${r("app.label.appearance")}</dt>
        <dd>${this.renderAppearance()}</dd>
      </dl>
      ${this.languageFailure?g("error",this.languageFailure):o}
    </airlock-card>`}renderLanguage(){let e=[["",r("app.language.browser")],["en",r("app.language.en")],["de",r("app.language.de")]];return i`<select
        aria-label=${r("app.label.language")}
        ?disabled=${this.language===void 0}
        @change=${t=>{this.setLanguage(t.target)}}
      >
        ${e.map(([t,s])=>i`<option value=${t} ?selected=${this.language===t}>${s}</option>`)}
      </select>`}renderAppearance(){let e=[["",r("app.appearance.browser")],["light",r("app.appearance.light")],["dark",r("app.appearance.dark")]];return i`<select
      aria-label=${r("app.label.appearance")}
      ?disabled=${this.appearance===void 0}
      @change=${t=>{this.setAppearance(t.target)}}
    >
      ${e.map(([t,s])=>i`<option value=${t} ?selected=${this.appearance===t}>${s}</option>`)}
    </select>`}renderSwitch(e){return e?i`<button class=${this.confirm?"danger":""} ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?r("app.button.release_confirm"):r("app.button.release")}
      </button>
      ${this.confirm?i`<button class="plain" @click=${()=>this.confirm=!1}>${r("common.cancel")}</button>`:o}`:i`<button class="danger" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        ${r("app.button.halt")}
      </button>`}};customElements.define("airlock-app",Ut);var ps=f`
  --ha-color-white: #ffffff;
  --ha-color-black: #000000;
  --ha-color-primary-05: #001721;
  --ha-color-primary-10: #002e3e;
  --ha-color-primary-20: #004156;
  --ha-color-primary-30: #006787;
  --ha-color-primary-40: #009ac7;
  --ha-color-primary-50: #18bcf2;
  --ha-color-primary-60: #37c8fd;
  --ha-color-primary-70: #7bd4fb;
  --ha-color-primary-80: #b9e6fc;
  --ha-color-primary-90: #dff3fc;
  --ha-color-primary-95: #eff9fe;
  --ha-color-neutral-05: #141414;
  --ha-color-neutral-10: #202020;
  --ha-color-neutral-20: #363636;
  --ha-color-neutral-30: #4a4a4a;
  --ha-color-neutral-40: #5e5e5e;
  --ha-color-neutral-50: #7a7a7a;
  --ha-color-neutral-60: #989898;
  --ha-color-neutral-70: #b1b1b1;
  --ha-color-neutral-80: #cccccc;
  --ha-color-neutral-90: #e6e6e6;
  --ha-color-neutral-95: #f3f3f3;
  --ha-color-red-05: #2a040b;
  --ha-color-red-10: #3e0913;
  --ha-color-red-20: #631323;
  --ha-color-red-30: #8a132c;
  --ha-color-red-40: #b30532;
  --ha-color-red-50: #dc3146;
  --ha-color-red-60: #f3676c;
  --ha-color-red-70: #fd8f90;
  --ha-color-red-80: #ffb8b6;
  --ha-color-red-90: #ffdedc;
  --ha-color-red-95: #fff0ef;
`,gs=f`
  --ha-color-focus: var(--ha-color-neutral-60);
  --ha-color-text-primary: var(--ha-color-neutral-05);
  --ha-color-text-secondary: var(--ha-color-neutral-40);
  --ha-color-text-disabled: var(--ha-color-neutral-60);
  --ha-color-border-primary-loud: var(--ha-color-primary-40);
  --ha-color-border-neutral-quiet: var(--ha-color-neutral-90);
  --ha-color-border-neutral-normal: var(--ha-color-neutral-60);
  --ha-color-border-neutral-loud: var(--ha-color-neutral-40);
  --ha-color-border-danger-loud: var(--ha-color-red-40);
  --ha-color-fill-primary-normal-resting: var(--ha-color-primary-90);
  --ha-color-fill-primary-normal-hover: var(--ha-color-primary-80);
  --ha-color-fill-neutral-quiet-resting: var(--ha-color-neutral-95);
  --ha-color-fill-neutral-quiet-hover: var(--ha-color-neutral-90);
  --ha-color-fill-neutral-normal-resting: var(--ha-color-neutral-90);
  --ha-color-fill-neutral-normal-hover: var(--ha-color-neutral-80);
  --ha-color-fill-disabled-quiet-resting: var(--ha-color-neutral-95);
  --ha-color-fill-disabled-quiet-hover: var(--ha-color-neutral-90);
  --ha-color-fill-disabled-normal-resting: var(--ha-color-neutral-95);
  --ha-color-fill-disabled-loud-resting: var(--ha-color-neutral-80);
  --ha-color-fill-danger-quiet-resting: var(--ha-color-red-95);
  --ha-color-fill-danger-loud-resting: var(--ha-color-red-50);
  --ha-color-fill-danger-loud-hover: var(--ha-color-red-40);
  --ha-color-on-primary-normal: var(--ha-color-primary-40);
  --ha-color-on-primary-loud: var(--ha-color-white);
  --ha-color-on-neutral-quiet: var(--ha-color-neutral-50);
  --ha-color-on-neutral-normal: var(--ha-color-neutral-40);
  --ha-color-on-disabled-quiet: var(--ha-color-neutral-80);
  --ha-color-on-disabled-normal: var(--ha-color-neutral-70);
  --ha-color-on-disabled-loud: var(--ha-color-neutral-95);
  --ha-color-on-danger-normal: var(--ha-color-red-40);
  --ha-color-on-danger-loud: var(--ha-color-white);
  --ha-color-form-background-disabled: var(--ha-color-neutral-80);

  --primary-color: var(--ha-color-primary-40);
  --primary-text-color: var(--ha-color-text-primary);
  --secondary-text-color: var(--ha-color-text-secondary);
  --disabled-text-color: #bdbdbd;
  --divider-color: rgba(0, 0, 0, 0.12);
  --outline-color: rgba(0, 0, 0, 0.12);
  --error-color: #db4437;
  --warning-color: #ffa600;
  --success-color: #43a047;
  --info-color: #039be5;
  --card-background-color: #ffffff;
  --primary-background-color: #fafafa;
  --secondary-background-color: #e5e5e5;
`,Tr=f`
  --ha-color-text-primary: var(--ha-color-white);
  --ha-color-text-secondary: var(--ha-color-neutral-80);
  --ha-color-border-neutral-quiet: var(--ha-color-neutral-40);
  --ha-color-border-neutral-normal: var(--ha-color-neutral-50);
  --ha-color-border-neutral-loud: var(--ha-color-neutral-70);
  --ha-color-border-danger-loud: var(--ha-color-red-50);
  --ha-color-fill-primary-normal-resting: var(--ha-color-primary-10);
  --ha-color-fill-primary-normal-hover: var(--ha-color-primary-20);
  --ha-color-fill-neutral-quiet-resting: var(--ha-color-neutral-05);
  --ha-color-fill-neutral-quiet-hover: var(--ha-color-neutral-10);
  --ha-color-fill-neutral-normal-resting: var(--ha-color-neutral-10);
  --ha-color-fill-neutral-normal-hover: var(--ha-color-neutral-20);
  --ha-color-fill-disabled-quiet-resting: var(--ha-color-neutral-10);
  --ha-color-fill-disabled-quiet-hover: var(--ha-color-neutral-20);
  --ha-color-fill-disabled-normal-resting: var(--ha-color-neutral-20);
  --ha-color-fill-disabled-loud-resting: var(--ha-color-neutral-30);
  --ha-color-fill-danger-quiet-resting: var(--ha-color-red-05);
  --ha-color-fill-danger-loud-resting: var(--ha-color-red-40);
  --ha-color-fill-danger-loud-hover: var(--ha-color-red-30);
  --ha-color-on-primary-normal: var(--ha-color-primary-60);
  --ha-color-on-neutral-quiet: var(--ha-color-neutral-70);
  --ha-color-on-neutral-normal: var(--ha-color-neutral-60);
  --ha-color-on-disabled-quiet: var(--ha-color-neutral-40);
  --ha-color-on-disabled-normal: var(--ha-color-neutral-50);
  --ha-color-on-disabled-loud: var(--ha-color-neutral-50);
  --ha-color-on-danger-normal: var(--ha-color-red-60);
  --ha-color-form-background-disabled: var(--ha-color-neutral-20);

  --primary-background-color: #111111;
  --card-background-color: #1c1c1c;
  --secondary-background-color: #282828;
  --primary-text-color: #e1e1e1;
  --secondary-text-color: #9b9b9b;
  --disabled-text-color: #6f6f6f;
  --divider-color: rgba(225, 225, 225, 0.12);
  --outline-color: rgba(225, 225, 225, 0.12);
`,fs=f`
  --airlock-accent-fill: var(--ha-color-primary-30);
  --airlock-accent-fill-hover: var(--ha-color-primary-20);
`,ms=f`
  --ha-space-1: 4px;
  --ha-space-2: 8px;
  --ha-space-3: 12px;
  --ha-space-4: 16px;
  --ha-space-5: 20px;
  --ha-space-6: 24px;
  --ha-space-10: 40px;
  --ha-border-radius-sm: 4px;
  --ha-border-radius-md: 8px;
  --ha-border-radius-lg: 12px;
  --ha-border-radius-xl: 16px;
  --ha-border-radius-pill: 9999px;
  --ha-card-border-radius: var(--ha-border-radius-lg);
  --ha-animation-duration-fast: 150ms;
  --ha-font-family-body: Roboto, Noto, sans-serif;
  --ha-font-family-code: monospace;
  --ha-font-size-s: 12px;
  --ha-font-size-m: 14px;
  --ha-font-size-l: 16px;
  --ha-font-size-xl: 20px;
  --ha-font-weight-medium: 500;
  --ha-font-weight-bold: 700;
`,Cr=f`
  html {
    color-scheme: light;
    ${ps}
    ${ms}
    ${gs}
    ${fs}
  }
  html[data-appearance="dark"] {
    color-scheme: dark;
    ${Tr}
  }
  @media (prefers-color-scheme: dark) {
    html:not([data-appearance="light"]) {
      color-scheme: dark;
      ${Tr}
    }
  }
  @media (prefers-reduced-motion: reduce) {
    html {
      --ha-animation-duration-fast: 1ms;
    }
  }
  body {
    margin: 0;
    background: var(--primary-background-color);
  }
`;var Lr=Cr.styleSheet;Lr&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Lr]);document.body.append(document.createElement("airlock-app"));
/*! Material Design Icons 7.4.47 (@mdi/js): information-outline,
 * alert-outline, alert-circle-outline, checkbox-marked-circle-outline.
 * Pictogrammers Free License, icons Apache-2.0. https://pictogrammers.com */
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
lit-html/directives/live.js:
  (**
   * @license
   * Copyright 2020 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)
*/
