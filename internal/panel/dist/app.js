var ze=globalThis,Pe=ze.ShadowRoot&&(ze.ShadyCSS===void 0||ze.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,ut=Symbol(),rn=new WeakMap,be=class{constructor(e,t,s){if(this._$cssResult$=!0,s!==ut)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Pe&&e===void 0){let s=t!==void 0&&t.length===1;s&&(e=rn.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),s&&rn.set(t,e))}return e}toString(){return this.cssText}},sn=n=>new be(typeof n=="string"?n:n+"",void 0,ut),f=(n,...e)=>{let t=n.length===1?n[0]:e.reduce((s,i,l)=>s+(d=>{if(d._$cssResult$===!0)return d.cssText;if(typeof d=="number")return d;throw Error("Value passed to 'css' function must be a 'css' function result: "+d+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+n[l+1],n[0]);return new be(t,n,ut)},an=(n,e)=>{if(Pe)n.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let s=document.createElement("style"),i=ze.litNonce;i!==void 0&&s.setAttribute("nonce",i),s.textContent=t.cssText,n.appendChild(s)}},ht=Pe?n=>n:n=>n instanceof CSSStyleSheet?(e=>{let t="";for(let s of e.cssRules)t+=s.cssText;return sn(t)})(n):n;var{is:Jr,defineProperty:Vr,getOwnPropertyDescriptor:Kr,getOwnPropertyNames:Zr,getOwnPropertySymbols:Gr,getPrototypeOf:Qr}=Object,Ne=globalThis,on=Ne.trustedTypes,Yr=on?on.emptyScript:"",Xr=Ne.reactiveElementPolyfillSupport,ve=(n,e)=>n,pt={toAttribute(n,e){switch(e){case Boolean:n=n?Yr:null;break;case Object:case Array:n=n==null?n:JSON.stringify(n)}return n},fromAttribute(n,e){let t=n;switch(e){case Boolean:t=n!==null;break;case Number:t=n===null?null:Number(n);break;case Object:case Array:try{t=JSON.parse(n)}catch{t=null}}return t}},dn=(n,e)=>!Jr(n,e),ln={attribute:!0,type:String,converter:pt,reflect:!1,useDefault:!1,hasChanged:dn};Symbol.metadata??=Symbol("metadata"),Ne.litPropertyMetadata??=new WeakMap;var M=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=ln){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let s=Symbol(),i=this.getPropertyDescriptor(e,s,t);i!==void 0&&Vr(this.prototype,e,i)}}static getPropertyDescriptor(e,t,s){let{get:i,set:l}=Kr(this.prototype,e)??{get(){return this[t]},set(d){this[t]=d}};return{get:i,set(d){let c=i?.call(this);l?.call(this,d),this.requestUpdate(e,c,s)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??ln}static _$Ei(){if(this.hasOwnProperty(ve("elementProperties")))return;let e=Qr(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(ve("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(ve("properties"))){let t=this.properties,s=[...Zr(t),...Gr(t)];for(let i of s)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[s,i]of t)this.elementProperties.set(s,i)}this._$Eh=new Map;for(let[t,s]of this.elementProperties){let i=this._$Eu(t,s);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let s=new Set(e.flat(1/0).reverse());for(let i of s)t.unshift(ht(i))}else e!==void 0&&t.push(ht(e));return t}static _$Eu(e,t){let s=t.attribute;return s===!1?void 0:typeof s=="string"?s:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let s of t.keys())this.hasOwnProperty(s)&&(e.set(s,this[s]),delete this[s]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return an(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,s){this._$AK(e,s)}_$ET(e,t){let s=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,s);if(i!==void 0&&s.reflect===!0){let l=(s.converter?.toAttribute!==void 0?s.converter:pt).toAttribute(t,s.type);this._$Em=e,l==null?this.removeAttribute(i):this.setAttribute(i,l),this._$Em=null}}_$AK(e,t){let s=this.constructor,i=s._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let l=s.getPropertyOptions(i),d=typeof l.converter=="function"?{fromAttribute:l.converter}:l.converter?.fromAttribute!==void 0?l.converter:pt;this._$Em=i;let c=d.fromAttribute(t,l.type);this[i]=c??this._$Ej?.get(i)??c,this._$Em=null}}requestUpdate(e,t,s,i=!1,l){if(e!==void 0){let d=this.constructor;if(i===!1&&(l=this[e]),s??=d.getPropertyOptions(e),!((s.hasChanged??dn)(l,t)||s.useDefault&&s.reflect&&l===this._$Ej?.get(e)&&!this.hasAttribute(d._$Eu(e,s))))return;this.C(e,t,s)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:s,reflect:i,wrapped:l},d){s&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,d??t??this[e]),l!==!0||d!==void 0)||(this._$AL.has(e)||(this.hasUpdated||s||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,l]of this._$Ep)this[i]=l;this._$Ep=void 0}let s=this.constructor.elementProperties;if(s.size>0)for(let[i,l]of s){let{wrapped:d}=l,c=this[i];d!==!0||this._$AL.has(i)||c===void 0||this.C(i,void 0,l,c)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(s=>s.hostUpdate?.()),this.update(t)):this._$EM()}catch(s){throw e=!1,this._$EM(),s}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};M.elementStyles=[],M.shadowRootOptions={mode:"open"},M[ve("elementProperties")]=new Map,M[ve("finalized")]=new Map,Xr?.({ReactiveElement:M}),(Ne.reactiveElementVersions??=[]).push("2.1.2");var ft=globalThis,cn=n=>n,De=ft.trustedTypes,un=De?De.createPolicy("lit-html",{createHTML:n=>n}):void 0,mt="$lit$",F=`lit$${Math.random().toFixed(9).slice(2)}$`,bt="?"+F,es=`<${bt}>`,G=document,ke=()=>G.createComment(""),ye=n=>n===null||typeof n!="object"&&typeof n!="function",vt=Array.isArray,bn=n=>vt(n)||typeof n?.[Symbol.iterator]=="function",gt=`[ 	
\f\r]`,we=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,hn=/-->/g,pn=/>/g,K=RegExp(`>|${gt}(?:([^\\s"'>=/]+)(${gt}*=${gt}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),gn=/'/g,fn=/"/g,vn=/^(?:script|style|textarea|title)$/i,wt=n=>(e,...t)=>({_$litType$:n,strings:e,values:t}),a=wt(1),Os=wt(2),qs=wt(3),N=Symbol.for("lit-noChange"),o=Symbol.for("lit-nothing"),mn=new WeakMap,Z=G.createTreeWalker(G,129);function wn(n,e){if(!vt(n)||!n.hasOwnProperty("raw"))throw Error("invalid template strings array");return un!==void 0?un.createHTML(e):e}var kn=(n,e)=>{let t=n.length-1,s=[],i,l=e===2?"<svg>":e===3?"<math>":"",d=we;for(let c=0;c<t;c++){let h=n[c],m,u,g=-1,v=0;for(;v<h.length&&(d.lastIndex=v,u=d.exec(h),u!==null);)v=d.lastIndex,d===we?u[1]==="!--"?d=hn:u[1]!==void 0?d=pn:u[2]!==void 0?(vn.test(u[2])&&(i=RegExp("</"+u[2],"g")),d=K):u[3]!==void 0&&(d=K):d===K?u[0]===">"?(d=i??we,g=-1):u[1]===void 0?g=-2:(g=d.lastIndex-u[2].length,m=u[1],d=u[3]===void 0?K:u[3]==='"'?fn:gn):d===fn||d===gn?d=K:d===hn||d===pn?d=we:(d=K,i=void 0);let k=d===K&&n[c+1].startsWith("/>")?" ":"";l+=d===we?h+es:g>=0?(s.push(m),h.slice(0,g)+mt+h.slice(g)+F+k):h+F+(g===-2?c:k)}return[wn(n,l+(n[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),s]},$e=class n{constructor({strings:e,_$litType$:t},s){let i;this.parts=[];let l=0,d=0,c=e.length-1,h=this.parts,[m,u]=kn(e,t);if(this.el=n.createElement(m,s),Z.currentNode=this.el.content,t===2||t===3){let g=this.el.content.firstChild;g.replaceWith(...g.childNodes)}for(;(i=Z.nextNode())!==null&&h.length<c;){if(i.nodeType===1){if(i.hasAttributes())for(let g of i.getAttributeNames())if(g.endsWith(mt)){let v=u[d++],k=i.getAttribute(g).split(F),R=/([.?@])?(.*)/.exec(v);h.push({type:1,index:l,name:R[2],strings:k,ctor:R[1]==="."?je:R[1]==="?"?Oe:R[1]==="@"?qe:Y}),i.removeAttribute(g)}else g.startsWith(F)&&(h.push({type:6,index:l}),i.removeAttribute(g));if(vn.test(i.tagName)){let g=i.textContent.split(F),v=g.length-1;if(v>0){i.textContent=De?De.emptyScript:"";for(let k=0;k<v;k++)i.append(g[k],ke()),Z.nextNode(),h.push({type:2,index:++l});i.append(g[v],ke())}}}else if(i.nodeType===8)if(i.data===bt)h.push({type:2,index:l});else{let g=-1;for(;(g=i.data.indexOf(F,g+1))!==-1;)h.push({type:7,index:l}),g+=F.length-1}l++}}static createElement(e,t){let s=G.createElement("template");return s.innerHTML=e,s}};function Q(n,e,t=n,s){if(e===N)return e;let i=s!==void 0?t._$Co?.[s]:t._$Cl,l=ye(e)?void 0:e._$litDirective$;return i?.constructor!==l&&(i?._$AO?.(!1),l===void 0?i=void 0:(i=new l(n),i._$AT(n,t,s)),s!==void 0?(t._$Co??=[])[s]=i:t._$Cl=i),i!==void 0&&(e=Q(n,i._$AS(n,e.values),i,s)),e}var He=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:s}=this._$AD,i=(e?.creationScope??G).importNode(t,!0);Z.currentNode=i;let l=Z.nextNode(),d=0,c=0,h=s[0];for(;h!==void 0;){if(d===h.index){let m;h.type===2?m=new re(l,l.nextSibling,this,e):h.type===1?m=new h.ctor(l,h.name,h.strings,this,e):h.type===6&&(m=new Me(l,this,e)),this._$AV.push(m),h=s[++c]}d!==h?.index&&(l=Z.nextNode(),d++)}return Z.currentNode=G,i}p(e){let t=0;for(let s of this._$AV)s!==void 0&&(s.strings!==void 0?(s._$AI(e,s,t),t+=s.strings.length-2):s._$AI(e[t])),t++}},re=class n{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,s,i){this.type=2,this._$AH=o,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=s,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=Q(this,e,t),ye(e)?e===o||e==null||e===""?(this._$AH!==o&&this._$AR(),this._$AH=o):e!==this._$AH&&e!==N&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):bn(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==o&&ye(this._$AH)?this._$AA.nextSibling.data=e:this.T(G.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:s}=e,i=typeof s=="number"?this._$AC(e):(s.el===void 0&&(s.el=$e.createElement(wn(s.h,s.h[0]),this.options)),s);if(this._$AH?._$AD===i)this._$AH.p(t);else{let l=new He(i,this),d=l.u(this.options);l.p(t),this.T(d),this._$AH=l}}_$AC(e){let t=mn.get(e.strings);return t===void 0&&mn.set(e.strings,t=new $e(e)),t}k(e){vt(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,s,i=0;for(let l of e)i===t.length?t.push(s=new n(this.O(ke()),this.O(ke()),this,this.options)):s=t[i],s._$AI(l),i++;i<t.length&&(this._$AR(s&&s._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let s=cn(e).nextSibling;cn(e).remove(),e=s}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},Y=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,s,i,l){this.type=1,this._$AH=o,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=l,s.length>2||s[0]!==""||s[1]!==""?(this._$AH=Array(s.length-1).fill(new String),this.strings=s):this._$AH=o}_$AI(e,t=this,s,i){let l=this.strings,d=!1;if(l===void 0)e=Q(this,e,t,0),d=!ye(e)||e!==this._$AH&&e!==N,d&&(this._$AH=e);else{let c=e,h,m;for(e=l[0],h=0;h<l.length-1;h++)m=Q(this,c[s+h],t,h),m===N&&(m=this._$AH[h]),d||=!ye(m)||m!==this._$AH[h],m===o?e=o:e!==o&&(e+=(m??"")+l[h+1]),this._$AH[h]=m}d&&!i&&this.j(e)}j(e){e===o?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},je=class extends Y{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===o?void 0:e}},Oe=class extends Y{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==o)}},qe=class extends Y{constructor(e,t,s,i,l){super(e,t,s,i,l),this.type=5}_$AI(e,t=this){if((e=Q(this,e,t,0)??o)===N)return;let s=this._$AH,i=e===o&&s!==o||e.capture!==s.capture||e.once!==s.once||e.passive!==s.passive,l=e!==o&&(s===o||i);i&&this.element.removeEventListener(this.name,this,s),l&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Me=class{constructor(e,t,s){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=s}get _$AU(){return this._$AM._$AU}_$AI(e){Q(this,e)}},yn={M:mt,P:F,A:bt,C:1,L:kn,R:He,D:bn,V:Q,I:re,H:Y,N:Oe,U:qe,B:je,F:Me},ts=ft.litHtmlPolyfillSupport;ts?.($e,re),(ft.litHtmlVersions??=[]).push("3.3.3");var $n=(n,e,t)=>{let s=t?.renderBefore??e,i=s._$litPart$;if(i===void 0){let l=t?.renderBefore??null;s._$litPart$=i=new re(e.insertBefore(ke(),l),l,void 0,t??{})}return i._$AI(n),i};var kt=globalThis,b=class extends M{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=$n(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return N}};b._$litElement$=!0,b.finalized=!0,kt.litElementHydrateSupport?.({LitElement:b});var ns=kt.litElementPolyfillSupport;ns?.({LitElement:b});(kt.litElementVersions??=[]).push("4.2.2");var _n={"common.cancel":"Abbrechen","common.sending":"Wird gesendet …","common.approve":"Freigeben","common.deny":"Ablehnen","common.by":"von {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Feld","common.label.application":"Anwendung","common.label.tool":"Tool","common.label.profile":"Profil","common.label.rules":"Regeln","common.label.area":"Bereich","common.label.entity":"Entität","common.label.app":"App","common.label.waiting_since":"Wartet seit","common.error.status":"Der Server antwortete mit {status}.","app.card.approvals":"Wartet auf Freigabe","app.card.clients":"Anwendungen","app.card.rules":"Regeln","app.card.in_force":"Was eine Anwendung darf","app.card.what_if":"Aufruf testen","app.card.written":"In Home Assistant geschrieben","app.card.changes":"Konfigurationsänderungen","app.card.audit":"Audit-Protokoll","app.label.state":"Zustand","app.label.version":"Version","app.label.rules_broken":"Regeln defekt","app.label.rules_checksum":"Prüfsumme der Regeln","app.label.page":"Prüfsumme der Seite","app.label.confinement":"AppArmor","app.confinement.unknown":"unbekannt","app.label.language":"Sprache","app.language.browser":"Wie der Browser","app.language.en":"English","app.language.de":"Deutsch","app.label.appearance":"Darstellung","app.appearance.browser":"Wie der Browser","app.appearance.light":"Hell","app.appearance.dark":"Dunkel","app.state.halted":"Angehalten: Jeder Tool-Aufruf wird abgelehnt","app.state.running":"Läuft","app.state.not_current":"Nicht aktuell; zuletzt gelesen: {state}","app.button.halt":"Alle Tool-Aufrufe anhalten","app.button.release":"Fortsetzen","app.button.release_confirm":"Zum Fortsetzen erneut drücken: Tools laufen wieder","app.notice.flagged.one":"{count} Objekt, das ha-airlock geschrieben hat, ist nach den geltenden Regeln nicht mehr erlaubt. Es läuft weiter, bis du es rückgängig machst oder änderst.","app.notice.flagged.other":"{count} Objekte, die ha-airlock geschrieben hat, sind nach den geltenden Regeln nicht mehr erlaubt. Sie laufen weiter, bis du sie rückgängig machst oder änderst.","app.notice.flagged_link":"Anzeigen","app.notice.room_link":"Zum Audit-Protokoll","nav.label":"Bereiche von ha-airlock","nav.overview":"Übersicht","nav.approvals":"Freigaben","nav.activity":"Aktivität","nav.rules":"Regeln","nav.access":"Zugriff","nav.applications":"Anwendungen","nav.settings":"Einstellungen","nav.badge.draft":"nicht angewendet","overview.waiting.one":"Aufruf wartet auf deine Freigabe","overview.waiting.other":"Aufrufe warten auf deine Freigabe","overview.flagged.one":"von {total} geschriebenen Objekten ist nicht mehr erlaubt","overview.flagged.other":"von {total} geschriebenen Objekten sind nicht mehr erlaubt","overview.calls.one":"Tool-Aufruf aufgezeichnet","overview.calls.other":"Tool-Aufrufe aufgezeichnet","overview.denied.one":"Tool-Aufruf von den Regeln abgelehnt","overview.denied.other":"Tool-Aufrufe von den Regeln abgelehnt","overview.rules.one":"Regel in Kraft","overview.rules.other":"Regeln in Kraft","overview.latest":"Neueste Einträge","overview.to_activity":"Alle Aktivitäten","list.search":"Suchen","list.loading":"Wird geladen …","list.value.none":"(keine)","list.facet.none":"Keine Werte.","list.facet.cut.one":"{count} weiterer Wert; seine Einträge findet die Suche.","list.facet.cut.other":"{count} weitere Werte; ihre Einträge findet die Suche.","list.facet.rule":"Regel","list.facet.kind":"Art","list.facet.state":"Zustand","list.filter.remove":"Diesen Filter entfernen","list.filter.clear":"Alle Filter löschen","list.saved.label":"Gespeichert:","list.saved.delete":"Gespeicherten Filter {name} löschen","list.saved.name":"Name des Filters","list.saved.store":"Speichern","list.saved.save":"Diesen Filter speichern","list.empty_filtered":"Nichts passt zum Filter.","list.empty_more":"Auf dieser Seite nichts; ältere Einträge können passen.","list.empty_older":"Nichts Älteres.","list.count":"{from}–{to} von {total}","list.newer":"Neuere","list.older":"Ältere","list.page_size":"Einträge pro Seite","list.per_page":"{count} pro Seite","list.change_state.made":"ausgeführt","list.change_state.failed":"nicht ausgeführt","list.change_state.undone":"rückgängig gemacht","list.change_state.forgotten":"vergessen","list.change_state.unconfirmed":"nicht bestätigt","list.change_state.restored":"gelöschter Eintrag zurückgegeben","audit.label.arguments":"Argumente","audit.label.duration":"Dauer","audit.label.diff":"Änderung","audit.label.files":"Konfigurationsdateien","audit.file.read":"gelesen {path}: {bytes} Bytes, {redactions} Werte geschwärzt","audit.file.list":"aufgelistet {path}: {shown} gezeigt, {hidden} vom Boden verborgen","audit.file.root":"der Konfigurationsordner","audit.label.rules_hash":"Prüfsumme der Regeln","audit.label.hash":"Prüfsumme des Eintrags","in_force.facet.effect":"Wirkung","in_force.label.class":"Zugriffsart","in_force.label.group":"Gruppieren nach","in_force.group.area":"Bereich","in_force.group.domain":"Domäne","in_force.group.none":"nicht gruppieren","in_force.group.no_area":"Ohne Bereich","cell.no_rule":"keine Regel","cell.raised":"verschärft","cell.by_content":"und beim Aufruf nach dem, was es tut","cell.stop":"Stopp: {stop}","audit.broken.title":"Das Audit-Protokoll ist nicht intakt.","audit.broken.detail":"{reason}. Die Einträge unten sind die vor dem Bruch.","audit.intact.one":"Das Protokoll ist vollständig und unverändert ({count} Eintrag geprüft).","audit.intact.other":"Das Protokoll ist vollständig und unverändert ({count} Einträge geprüft).","audit.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. Argumente werden wie aufgezeichnet angezeigt, nach der Schwärzung, und hier gekürzt; die Datei enthält sie vollständig.","audit.intact_part.one":"Der für diese Seite gelesene Eintrag ist unverändert ({count} Eintrag geprüft, {first} bis {last}).","audit.intact_part.other":"Die für diese Seite gelesenen Einträge sind vollständig und unverändert ({count} Einträge geprüft, {first} bis {last}).","audit.count":"{shown} angezeigt, {total} passen in den Einträgen {first} bis {last}","audit.segments.one":"Das Audit-Log liegt in {count} Datei","audit.segments.other":"Das Audit-Log liegt in {count} Dateien","audit.segments.note":"Eine gewachsene Datei wird geschlossen, und das Audit-Log geht in der nächsten weiter. Was noch gilt, etwa die Regeln, ein Anhalten und beendete Freigaben, wird übernommen, sodass sich nichts ändert, wenn eine alte Datei fehlt. Alle geschlossenen Dateien werden nach jedem Start einmal geprüft.","audit.segments.wrong":"Eine Datei des Audit-Logs ist nicht intakt oder fehlt.","audit.segments.records":"Einträge {first} bis {last}","audit.segments.from":"Einträge ab {first}","audit.segments.size":"{size} MiB","audit.segments.active":"in Gebrauch, geprüft","audit.segments.unchecked":"seit dem Start noch nicht geprüft","audit.segments.verified":"geprüft, unverändert","audit.segments.broken":"nicht intakt","audit.segments.missing":"fehlt, und kein Eintrag sagt, wer sie entfernt hat","audit.segments.removed":"entfernt von {by}, siehe Eintrag {record}","audit.segments.gone_before":"Einträge {first} bis {last} fehlten schon vorher","audit.remove.button":"Bis hierher entfernen","audit.remove.confirm":"Alle Dateien bis Eintrag {last} werden mit allen Einträgen darin endgültig gelöscht. Was noch gilt, bleibt, und die Entfernung wird mit deiner Benutzerkennung aufgezeichnet. Kopiere die Dateien vorher, falls du sie noch brauchst: Sie lassen sich auch einzeln prüfen.","audit.remove.button_confirm":"Diese Dateien löschen","audit.remove.done":"Die Dateien bis Eintrag {last} wurden entfernt.","audit.label.carried":"Übernommen","audit.column.event":"Ereignis","audit.column.result":"Ergebnis","audit.filter.writes_once":"Jeder Schreibvorgang einmal","audit.empty":"Noch nichts aufgezeichnet.","audit.empty_part":"Kein Treffer in den durchsuchten Dateien, Einträge {first} bis {last}. Ältere Dateien können einen enthalten: weiter mit „Ältere“.","audit.empty_part_none":"Für diese Seite ließ sich kein Eintrag lesen. Ältere Dateien können einen Treffer enthalten: weiter mit „Ältere“.","audit.empty_broken":"Vor dem Bruch wurde nichts gefunden; was danach kommt, wurde nicht durchsucht.","audit.omitted":"{count} ausgelassen","audit.omitted_by.rules":"{count} nach den Regeln","audit.omitted_by.removed":"{count} inzwischen entfernt","audit.omitted_by.secret_state":"{count} Passwort","audit.omitted_by.presence":"{count} wo jemand ist","audit.omitted_by.unregistered":"{count} nicht registriert","audit.omitted_by.no_entity":"{count} ohne Entität","audit.omitted_by.cut":"{count} von vor der heutigen Entität","audit.omitted_by.own_app":"{count} eigene App","audit.omitted_by.unplaced":"{count} in einem unbekannten Bereich oder Gerät","audit.duration":"{ms} ms","audit.label.decision":"Entscheidung","audit.label.tool":"Tool","audit.label.outcome":"Ausgang","audit.label.announced":"Angekündigt als","audit.label.announced_arguments":"Angekündigte Argumente","audit.pair.record":"Eintrag {seq}","audit.pair.record_event":"Eintrag {seq}: {event}","audit.pair.none":"Noch keiner aufgezeichnet.","audit.mark.announced":"Ausgang in Eintrag {seq}","audit.mark.open":"noch kein Ausgang","audit.mark.unknown":"Ausgang unbekannt","audit.mark.outcome":"angekündigt als Eintrag {seq}","audit.unknown.title":"Der Ausgang eines Schreibvorgangs ist unbekannt.","audit.unknown.one":"{count} Schreibvorgang wurde angekündigt, sein Ausgang ist unbekannt: Home Assistant hat nicht geantwortet oder während der Ausführung einen Fehler gemeldet, oder der Server wurde beendet, bevor er ihn festhalten konnte. Prüfe in Home Assistant, ob er ausgeführt wurde.","audit.unknown.other":"{count} Schreibvorgänge wurden angekündigt, ihr Ausgang ist unbekannt: Home Assistant hat nicht geantwortet oder während der Ausführung einen Fehler gemeldet, oder der Server wurde beendet, bevor er sie festhalten konnte. Prüfe in Home Assistant, ob sie ausgeführt wurden.","audit.unknown.link":"Diese Einträge zeigen","audit.open.one":"{count} Schreibvorgang ist angekündigt und hat noch keinen Ausgang: Eintrag {records}.","audit.open.other":"{count} Schreibvorgänge sind angekündigt und haben noch keinen Ausgang: Einträge {records}.","changes.done":"Rückgängig gemacht. Das Objekt ist wieder so wie vor der Änderung.","changes.done_differs":"Rückgängig gemacht. Home Assistant hat nicht zurückgegeben: {fields}.","changes.kept.title":"Von Home Assistant behalten, beim Rückgängigmachen zurückgegeben","changes.kept.unrecorded":"Was Home Assistant neben diesem Objekt behalten hat, etwa Labels und Bereich, wurde bei dieser Löschung nicht festgehalten. Prüfe es nach dem Rückgängigmachen.","changes.kept.column.value":"Wert","changes.referrers.title":"Verweist darauf (wird nicht geändert)","changes.referrers.none":"Nichts verweist darauf.","changes.empty":"Über ha-airlock wurde keine Konfiguration geändert.","changes.cut.one":"{count} Änderung, die sich rückgängig machen ließ, ist nicht mehr gespeichert: Eine neuere hat ihren Platz bekommen. Sie fiel am {time} weg.","changes.cut.other":"{count} Änderungen, die sich rückgängig machen ließen, sind nicht mehr gespeichert: Neuere haben ihre Plätze bekommen. Die letzte fiel am {time} weg.","changes.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. „Nachher“ ist das, was Home Assistant nach der Änderung enthielt, von ha-airlock zurückgelesen. Rückgängig machen schreibt „Vorher“ zurück, und nur, wenn das Objekt noch so ist, wie „Nachher“ es zeigt; das wird beim Drücken geprüft.","changes.title.created":"{what} erstellt","changes.title.deleted":"{what} gelöscht","changes.title.changed":"{what} geändert","changes.title.created_named":"{kind} „{name}“ erstellt ({object})","changes.title.deleted_named":"{kind} „{name}“ gelöscht ({object})","changes.title.changed_named":"{kind} „{name}“ geändert ({object})","changes.title.renamed":"{kind} „{before}“ → „{after}“ geändert ({object})","changes.not_made":"— nicht ausgeführt: {reason}","changes.unconfirmed":"— geschrieben, aber nicht bestätigt: {reason}","changes.restored":"— Home Assistant hat ihm zurückgegeben, was es von einem gelöschten Objekt behielt, und es konnte nicht zurückgenommen werden: {reason}","changes.undone":"— rückgängig gemacht","changes.forgotten":"— vergessen","changes.details":"Vorher und nachher","changes.column.before":"Vorher","changes.column.after":"Nachher","changes.button.undo":"Rückgängig machen","changes.button.undoing":"Wird rückgängig gemacht …","changes.button.undo_confirm":"Rückgängig machen bestätigen","changes.button.forget":"Vergessen","changes.button.forgetting":"Wird vergessen …","changes.button.forget_confirm":"Vergessen bestätigen","changes.forget.confirm":"Home Assistant hat {what} nicht mehr. Vergessen schreibt nichts in Home Assistant: Das Objekt verschwindet von der Karte dessen, was ha-airlock geschrieben hat, seine Änderungen bleiben hier als „vergessen“ stehen und lassen sich nicht mehr rückgängig machen. Kommt es zurück, etwa aus einer Sicherung, wird es nicht wieder aufgeführt.","changes.forget.done":"Vergessen: {what}.","changes.undo.deletes":"Rückgängig machen löscht in Home Assistant: {what}.","changes.undo.restores":"Rückgängig machen stellt in Home Assistant den Stand vor der Änderung wieder her: {what}.","changes.undo.empties":"Rückgängig machen lässt dies in Home Assistant ohne Ansichten zurück: {what}. Vor der Änderung hielt Home Assistant keine Konfiguration dafür und zeigte eine selbst erzeugte; Rückgängig machen bringt diese nicht zurück.","changes.check.unchecked":"Konnte nicht mit Home Assistant abgeglichen werden; beim Drücken wird erneut geprüft.","changes.check.not_undoable":"Rückgängig machen nicht angeboten: Diese Änderung kann dieser Server nicht rückgängig machen.","changes.check.rule_label":"Rückgängig machen nicht angeboten: Das Objekt ist ein Label, das die Regeln des Besitzers nennen.","changes.check.in_use":"Rückgängig machen nicht angeboten: Das Objekt wird noch verwendet.","changes.check.gone":"Rückgängig machen nicht angeboten: Home Assistant findet das Objekt nicht mehr.","changes.check.forgotten":"Rückgängig machen nicht angeboten: Das Objekt wurde vergessen.","changes.check.rules_unread":"Rückgängig machen nicht angeboten: Die Regeln des Besitzers können nicht gelesen werden; kein Label wird zurückgeändert.","changes.check.changed_since":"Rückgängig machen nicht angeboten: Das Objekt wurde seitdem in Home Assistant geändert.","changes.check.expired":"Rückgängig machen nicht angeboten: Home Assistant behält nicht mehr, was zum gelöschten Objekt gehörte. Seine Konfiguration steht oben und kann von Hand wieder angelegt werden.","approvals.done.approved":"Freigegeben. Der Aufruf läuft jetzt, wenn die Anwendung noch wartet, sonst sobald sie ihn wiederholt.","approvals.done.denied":"Abgelehnt. Der Aufruf läuft nicht.","approvals.empty":"Kein Aufruf wartet.","approvals.label.state_now":"Zustand jetzt","approvals.label.decided_by":"Entschieden durch","approvals.use.control":"zum Schalten","approvals.use.notify":"zum Senden einer Nachricht","approvals.use.read":"zum Lesen","approvals.label.source":"Quelle","approvals.source_unlisted":"setzt, was die eigene Liste nicht zulässt (eine Quelle oder ein Klangmodus, die der Player nicht aufführt, andere Optionen als die des Helfers), oder die Liste kann nicht gelesen werden","approvals.state_unknown":"unbekannt","approvals.swatch":"Die Farbe {colour}","approvals.verb.creates":"Erstellt","approvals.verb.deletes":"Löscht","approvals.verb.changes":"Ändert","approvals.label.requested_by":"Angefragt von","approvals.label.arguments":"Argumente","approvals.column.now":"Jetzt","approvals.column.after":"Nachher","approvals.note.creation":"Dieses Objekt ist neu: Jeder Wert in der Tabelle wurde von der Anwendung gewählt.","approvals.note.deletion":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.update":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen; die Spalte „Nachher“ ist das, was die Anwendung verlangt. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.summary":"Die fett gedruckte Zeile hat ha-airlock aus den Argumenten geschrieben, nicht die Anwendung. Die Freigabe gilt für genau diesen Aufruf, einmal.","approvals.title.system":"Eine Systemaktion","approvals.note.system":"Sie wirkt auf Home Assistant als Ganzes und kann nicht rückgängig gemacht werden: ha-airlock hält keinen Stand davor fest, und die Seite bietet dafür kein Rückgängig.","clients.done.approved":"Mit dem Profil {profile} freigegeben. Die Anwendung fährt von selbst fort.","clients.done.denied":"Abgelehnt. Die Anwendung wird darüber informiert.","clients.done.revoked":"Zugriff widerrufen. Die Anwendung hat sofort keinen Zugriff mehr.","clients.waiting.heading":"Wartet auf Freigabe","clients.waiting.empty":"Keine Anwendung wartet.","clients.label.identified_by":"Erkannt an","clients.label.answer_to":"Antwort geht an","clients.loopback":"— eine Adresse auf dem Computer, auf dem die Anwendung läuft. Jedes Programm auf diesem Computer kann sich als diese Anwendung ausgeben.","clients.note.approve_only":"Nur freigeben, wenn dies gerade eben selbst gestartet wurde und der Code oben derselbe ist, den der Browser anzeigt.","clients.profile.choose":"auswählen …","clients.note.remote":"Eine Anwendung mit dem Profil remote liest und steuert nur, was eine Regel öffnet, die sie oder das Profil remote nennt. Was eine Regel auch sagt: Sie ändert nie die Konfiguration, startet keine Systemaktion und liest weder Home Assistants Dateien noch Roh-Logs noch die Diagnosen, deren Text nennen kann, wo jemand ist; sie liest keine Entität, die sagt, wo jemand ist, steuert kein Schloss, keine Alarmanlage, kein Garagen-, Tür- oder Tor-Cover, kein Gasventil, keine Einstellung und keinen Knopf eines Geräts, das eines davon trägt, und keinen Text im Passwortmodus, und ihren Ergebnissen fehlen die Attribute, die sagen, wo jemand ist.","clients.unopened":"Keine Regel nennt diese Anwendung oder das Profil remote: Jeder ihrer Aufrufe wird abgelehnt.","clients.approved.heading":"Freigegeben","clients.approved.empty":"Keine Anwendung ist freigegeben.","clients.label.approved":"Freigegeben","clients.label.last_used":"Zuletzt verwendet","clients.revoke.confirm":"Diesen Zugriff widerrufen? Die Anwendung hat sofort keinen Zugriff mehr.","clients.button.revoke":"Widerrufen","clients.button.revoke_access":"Zugriff widerrufen","rules.summary":"{name} ({id}): {classes} – {effect}, für {whom}; wählt {selects}","rules.summary.off":"{summary}, ausgeschaltet","rules.whom.client":"Anwendung {client}","rules.whom.clients":"Anwendungen {client}","rules.whom.profile":"Profil {profile}","rules.whom.profiles":"Profile {profile}","rules.whom.every":"alle lokalen Anwendungen","rules.done.applied.one":"Angewendet: {count} Regel gilt, im Audit-Protokoll aufgezeichnet.","rules.done.applied.other":"Angewendet: {count} Regeln gelten, im Audit-Protokoll aufgezeichnet.","rules.done.accepted":"Akzeptiert: Die gespeicherten Regeln gelten wieder, und die Annahme ist aufgezeichnet.","rules.done.reset":"Zurückgesetzt: Die einzige Regel ist „{name}“, und das Zurücksetzen ist aufgezeichnet.","rules.preset.not_json":"Die Regeln als Text sind kein JSON; korrigiere sie, bevor du eine Vorlage hinzufügst.","rules.preset.no_list":"Die Regeln als Text enthalten keine Liste von Regeln; korrigiere sie, bevor du eine Vorlage hinzufügst.","rules.preset.added":"„{name}“ ist zu deinen Änderungen hinzugefügt. Prüfe sie, um zu sehen, was sich ändert, und wende sie dann an.","rules.broken.title":"Jeder Tool-Aufruf wird abgelehnt.","rules.broken.acceptable":"Unten stehen die gespeicherten Regeln, wie sie gelten würden. Nur akzeptieren, wenn bekannt ist, wer sie geändert hat und warum.","rules.button.accept":"Diese Regeln akzeptieren","rules.button.accept_confirm":"Zum Akzeptieren erneut drücken: Diese Regeln entscheiden jeden Aufruf","rules.broken.unusable":"Die gespeicherte Datei ist nicht verwendbar und kann daher nicht akzeptiert werden. Sie lautet:","rules.button.reset":"Auf „{name}“ zurücksetzen","rules.button.reset_confirm":"Zum Zurücksetzen erneut drücken: Nur „{name}“ bleibt","rules.in_force.one":"{count} Regel gilt. Sie entscheidet jeden Tool-Aufruf; ein Aufruf, auf den sie nicht zutrifft, wird abgelehnt, und eine Liste lässt weg, was sie nicht erlaubt. Eine Konfigurationsänderung braucht immer deine Freigabe, für den Aufruf selbst oder durch eine Arbeitssitzung.","rules.in_force.other":"{count} Regeln gelten. Sie entscheiden jeden Tool-Aufruf, mit der strengsten zutreffenden Wirkung; ein Aufruf, auf den keine Regel zutrifft, wird abgelehnt, und eine Liste lässt weg, was keine Regel erlaubt. Eine Konfigurationsänderung braucht immer deine Freigabe, für den Aufruf selbst oder durch eine Arbeitssitzung.","rules.label.draft":"Regeln als Text (JSON)","rules.button.check":"Prüfen","rules.button.apply":"Anwenden","rules.button.apply_confirm":"Zum Anwenden erneut drücken: Dies lockert die Regeln","rules.button.discard":"Änderungen verwerfen","rules.button.reread":"Regeln neu lesen","rules.note.apply":"Anwenden wird angeboten, sobald die Änderungen geprüft sind, und nur für das Geprüfte. Prüfsumme der geltenden Regeln:","rules.invalid":"Die Änderungen können nicht angewendet werden: {error}","rules.checked.heading":"Was sich durch Anwenden ändert","rules.checked.edited":"Die Regeln wurden nach der Prüfung bearbeitet. Prüfe sie erneut.","rules.checked.stale":"Die geltenden Regeln haben sich geändert, seit diese Seite sie gelesen hat. Verwirf deine Änderungen oder kopiere sie, und gehe von den geltenden Regeln aus.","rules.checked.loosens":"Diese Änderungen lockern die Regeln: Sie lassen Aufrufe laufen, die jetzt abgelehnt werden oder warten.","rules.checked.none":"Keine Regel ändert sich.","rules.checked.added":"Hinzugefügt:","rules.checked.removed":"Entfernt:","rules.checked.changed":"Geändert:","rules.checked.line_loosens":"— lockert","rules.effects.unread":"Was sie für jede Entität ändern, konnte nicht gelesen werden: Home Assistant war nicht lesbar: {reason}. Die Regeln oben werden trotzdem verglichen.","rules.effects.none":"Für die freigegebenen Anwendungen wird keine Entität anders entschieden.","rules.effects.some":"Für die freigegebenen Anwendungen werden diese Entitäten anders entschieden:","rules.effects.column.class":"Zugriffsart","rules.effects.column.from":"Von","rules.effects.column.to":"Zu","rules.effects.column.entities":"Entitäten","rules.effects.more":"{count}: {examples} und {more} weitere","rules.effects.note":"Tools, die keine Entität nennen, werden nur anhand der Regeln oben verglichen.","rules.written.some":"Was ha-airlock geschrieben hat und diese Änderungen anders entscheiden:","rules.written.none":"Nichts, was ha-airlock geschrieben hat, wird durch diese Änderungen anders entschieden.","rules.written.unread":"Was ha-airlock geschrieben hat, konnte unter diesen Änderungen nicht entschieden werden: Home Assistant war nicht lesbar: {reason}. Ob sie es anders entscheiden, ist nicht bekannt.","rules.written.state.allowed":"erlaubt","rules.written.state.flagged":"nicht mehr erlaubt","rules.written.state.undecided":"nicht entschieden","rules.written.undecided":"konnte nicht entschieden werden: {reason}","rules.written.rules":"Regeln: {rules}","rules.presets.heading":"Vorlagen","rules.presets.note":"Eine Vorlage wird zu deinen Änderungen hinzugefügt; prüfe und wende sie an, damit sie gilt.","rules.presets.add":"Hinzufügen","rules.mode.label":"Wie die Regeln bearbeitet werden","rules.mode.form":"Formular","rules.mode.text":"Text","rules.button.new":"Neue Regel","rules.bar.label":"Nicht angewendete Änderungen","rules.bar.draft":"nicht angewendet","rules.bar.none":"Keine offenen Änderungen.","rules.bar.text_only":"Die Regeln als Text sind kein Regelsatz, den das Formular lesen kann; prüfe sie, um zu sehen, warum.","rules.bar.summary.one":"{count} Regel neu oder geändert, {removed} entfernt","rules.bar.summary.other":"{count} Regeln neu oder geändert, {removed} entfernt","rules.filter.search":"Suchen: Name, ID, Bereich, Label …","rules.filter.effect":"Wirkung","rules.filter.effect_all":"Jede Wirkung","rules.filter.class":"Zugriffsart","rules.filter.class_all":"Jede Zugriffsart","rules.filter.changed":"Nur, was nicht angewendet ist","rules.filter.count.one":"{shown} von {count} Regel","rules.filter.count.other":"{shown} von {count} Regeln","rules.column.on":"An","rules.column.rule":"Regel","rules.column.selects":"Gilt für","rules.column.classes":"Zugriffsarten","rules.column.effect":"Wirkung","rules.column.except":"außer {except}","rules.mark.added":"neu","rules.mark.changed":"geändert","rules.form.none":"Wähle eine Regel in der Tabelle oder lege eine neue an.","rules.form.malformed":"Diese Regel lässt sich im Formular nicht bearbeiten: {fields} haben nicht die Form einer Regel. Bearbeite sie als Text; die Prüfung sagt, was falsch ist.","rules.form.unreadable":"Das Formular kann die Regeln nicht lesen ({error}); bearbeite sie als Text.","rules.form.new_name":"Neue Regel","rules.form.name":"Name","rules.form.id":"ID:","rules.form.enabled":"Eingeschaltet","rules.form.whom":"Für","rules.form.whom.every":"Alle lokalen Anwendungen","rules.form.whom.profile":"Profile","rules.form.whom.client":"Anwendungen","rules.form.whom.remote_grant":"(auch ihre Remote-Freigabe)","rules.form.subject":"Gilt für (jede Art von Bedingung, die angegeben ist, muss zutreffen; ein Wert je Art genügt)","rules.form.except":"Ausgenommen (jede Art von Bedingung, die angegeben ist, muss zutreffen; ein Wert je Art genügt)","rules.form.only_all":"Erfasst nur, was all das zugleich erfüllt: {kinds}. Soll eines davon genügen, lege für jedes eine eigene Regel an.","rules.form.except_only_all":"Nimmt nur aus, was all das zugleich erfüllt: {kinds}.","rules.and":"und","rules.form.all":"alles","rules.form.add_condition":"+ Bedingung","rules.form.add_exception":"+ Ausnahme","rules.form.classes":"Zugriffsarten","rules.form.remote_closed":"Dem Profil remote wird nie eine Änderung der Konfiguration, eine Systemaktion oder das Lesen von Dateien gegeben: Für diese Zugriffsarten entscheidet diese Regel nichts.","rules.form.effect":"Wirkung","rules.form.effect_refused":"* Eine gewählte Zugriffsart nimmt diese Wirkung nicht; die Prüfung lehnt die Änderungen ab.","rules.form.whole_refused":"* Eine gewählte Zugriffsart ist eine Systemaktion: Sie hat kein Ziel, das sich auswählen ließe. Die Regel muss für „alles“ gelten, ohne Ausnahme, sonst lehnt die Prüfung die Änderungen ab.","rules.form.remove_rule":"Regel löschen","rules.form.remove_confirm":"Zum Löschen erneut drücken – gilt erst nach „Anwenden“","rules.form.search":"Nach Name oder ID suchen; Enter übernimmt eine ID wie getippt","rules.form.more.one":"{count} weiterer Treffer; tippe mehr, um die Liste einzugrenzen.","rules.form.more.other":"{count} weitere Treffer; tippe mehr, um die Liste einzugrenzen.","rules.form.count.one":"{count} Entität","rules.form.count.other":"{count} Entitäten","rules.form.series.one":"{count} Statistik","rules.form.series.other":"{count} Statistiken","rules.form.unknown":"Home Assistant unbekannt","rules.form.remove":"{id} entfernen","rules.form.list.entities":"Entitäten","rules.form.list.domains":"Domänen","rules.form.list.devices":"Geräte","rules.form.list.areas":"Bereiche","rules.form.list.floors":"Etagen","rules.form.list.labels":"Labels","rules.form.list.device_classes":"Geräteklassen","rules.form.list.integrations":"Integrationen","rules.form.list.entity_categories":"Entitätskategorien","rules.form.list.statistics":"Externe Statistiken","in_force.no_client":"Noch ist keine Anwendung freigegeben, daher gelten für keine Regeln.","in_force.label.domain":"Domäne","in_force.loading":"Wird geladen …","in_force.label.list_tools":"Listen-Tools","in_force.no_entity":"Keine Entität trifft zu.","in_force.label.in_registry":"Registriert","in_force.yes":"ja","in_force.no":"nein","in_force.label.devices":"Geräte","in_force.label.floor":"Etage","in_force.label.labels":"Labels","in_force.label.device_class":"Geräteklasse","in_force.label.integration":"Integration","in_force.label.entity_category":"Entitätskategorie","in_force.no_rule":"Keine Regel trifft zu.","what_if.no_client":"Noch ist keine Anwendung freigegeben, daher lässt sich kein Aufruf testen.","what_if.intro":"Was ha-airlock mit einem Aufruf tun würde, nach den geltenden Regeln und Home Assistant, wie es jetzt ist. Nichts läuft, nichts wird angefragt und nichts wird aufgezeichnet.","what_if.label.arguments":"Argumente (JSON)","what_if.button.foresee":"Testen","what_if.not_json":"Die Argumente sind kein JSON.","what_if.asking":"Wird abgefragt …","what_if.outcome.refused":"Abgelehnt, bevor er läuft.","what_if.outcome.filtered":"Läuft; danach entscheidet der Filter jedes Element, die Regeln oben sagen also nur, dass die Liste läuft.","what_if.outcome.approval":"Wartet auf deine Freigabe auf dieser Seite.","what_if.outcome.runs":"Läuft.","what_if.label.kill_switch":"Angehalten","what_if.halted":"Ja: Der Aufruf wird allein deshalb abgelehnt. Unten steht, worauf er trifft, sobald Tool-Aufrufe wieder laufen.","what_if.label.decision":"Entscheidung","what_if.label.outcome":"Ergebnis","what_if.label.record":"Eintrag","what_if.label.changes":"Ändert","common.error.detail":"{message} Ursache: {detail}","error.request.too_large":"Die Anfrage ist zu groß.","error.request.shape":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.request.not_json":"Die Anfrage muss JSON sein.","error.request.not_administrator":"Nur ein Administrator von Home Assistant kann ha-airlock verwalten.","error.request.page_out_of_date":"Die Seite ist veraltet. Öffne ha-airlock erneut.","error.answer_not_encoded":"Die Antwort konnte nicht kodiert werden.","error.home_assistant_unread":"Home Assistant konnte nicht gelesen werden.","error.audit.record_number":"Das ist keine Eintragsnummer.","error.audit.unread":"Das Audit-Protokoll konnte nicht gelesen werden.","error.audit.remove_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.audit.not_removable":"Mit diesem Eintrag endet keine geschlossene Datei des Audit-Logs. Lade die Seite neu.","error.audit.backup":"Es wurde nichts entfernt: Gerade läuft ein Backup. Versuche es danach erneut; läuft keines, starte die App neu.","error.audit.removal_pending":"Es wurde nichts entfernt: Eine Entfernung von mehr Dateien steht im Audit-Log und ist nicht beendet. Entferne bis zu deren Eintrag oder weiter, oder starte die App neu, wenn kein Backup läuft.","error.audit.not_removed":"Die Dateien wurden nicht oder nicht alle entfernt. Sieh im Protokoll der App nach; steht die Entfernung im Audit-Log, beendet sie der nächste Start, bei dem kein Backup läuft.","error.audit.failed":"Das Audit-Protokoll nimmt nach einem fehlgeschlagenen Schreiben keine Einträge mehr an, daher lehnt ha-airlock jeden Schreibvorgang ab, bis es neu gestartet wird. Starte ha-airlock neu; die folgende Ursache sagt, was aus diesem wurde.","error.audit.announcements":"Diese Auswahl für die angekündigten Einträge kennt die Liste nicht.","error.page.limit":"Das ist keine Anzahl von Einträgen je Seite.","error.changes.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.changes.cursor":"Diese Änderung gibt es nicht (mehr).","error.list.cursor":"Die Liste enthält den Eintrag nicht mehr, nach dem diese Seite begann.","error.changes.unknown":"Diese Änderung gibt es nicht (mehr).","error.changes.undone":"Nicht rückgängig gemacht: Die Änderung wurde bereits rückgängig gemacht.","error.changes.not_made":"Nicht rückgängig gemacht: Die Änderung wurde nicht ausgeführt; es gibt nichts rückgängig zu machen.","error.changes.not_undoable":"Nicht rückgängig gemacht: Diese Änderung kann dieser Server nicht rückgängig machen.","error.changes.changed_since":"Nicht rückgängig gemacht: Das Objekt hat sich seitdem geändert.","error.changes.rule_label":"Nicht rückgängig gemacht: Das Objekt ist ein Label, das die Regeln des Besitzers nennen; ha-airlock ändert es nicht.","error.changes.unchecked":"Nicht rückgängig gemacht: Das Objekt konnte nicht aus Home Assistant gelesen werden.","error.changes.in_use":"Nicht rückgängig gemacht: Das Objekt wird noch verwendet.","error.changes.gone":"Nicht rückgängig gemacht: Home Assistant findet das Objekt nicht mehr.","error.changes.expired":"Nicht rückgängig gemacht: Home Assistant behält nicht mehr, was zum gelöschten Objekt gehörte.","error.changes.rules_unread":"Nicht rückgängig gemacht: Die Regeln des Besitzers können nicht gelesen werden; kein Label wird zurückgeändert.","error.changes.failed":"Das Rückgängigmachen meldete ein Problem.","error.changes.forgotten":"Nicht rückgängig gemacht: Das Objekt wurde vergessen.","error.changes.busy":"Nichts getan: Ein anderes Rückgängigmachen oder Vergessen läuft noch. Versuche es gleich noch einmal.","error.changes.not_announced":"Nicht rückgängig gemacht: Das Rückgängigmachen konnte nicht vorab im Audit-Protokoll festgehalten werden; es wurde nichts geändert.","error.forget.forgotten":"Nicht vergessen: Das Objekt wurde bereits vergessen.","error.forget.undone":"Nicht vergessen: Die Änderung wurde rückgängig gemacht.","error.forget.not_forgettable":"Nicht vergessen: Nur die neueste geltende Änderung einer Szene, eines Skripts oder einer Automation kann vergessen werden.","error.forget.not_gone":"Nicht vergessen: Home Assistant hat das Objekt noch.","error.forget.unchecked":"Nicht vergessen: Das Objekt konnte nicht aus Home Assistant gelesen werden.","error.forget.writing":"Nicht vergessen: Ein Schreibvorgang für das Objekt läuft noch.","error.forget.failed":"Das Vergessen meldete ein Problem.","error.forget.not_announced":"Nicht vergessen: Das Vergessen konnte nicht vorab im Audit-Protokoll festgehalten werden; es wurde nichts geändert.","error.opened.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.opened.not_as_shown":"Nichts bestätigt: Eine Entität hat sich erneut geändert oder wartet nicht mehr. Sieh dir die Liste noch einmal an.","error.opened.unrecorded":"Nichts bestätigt: Es konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.decision_unrecorded":"Die Entscheidung konnte nicht aufgezeichnet werden und ist nicht wirksam geworden.","error.approvals.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.approvals.gone":"Dieser Aufruf ist abgelaufen oder wurde bereits entschieden.","error.clients.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.clients.profile":"Wähle das Profil, mit dem die Anwendung freigegeben wird.","error.clients.gone":"Diese Anfrage ist abgelaufen oder wurde bereits entschieden.","error.clients.grant_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.clients.grant_gone":"Diese Anwendung ist nicht mehr freigegeben.","error.clients.revoke_unsaved":"Der Zugriff ist jetzt beendet, aber das konnte nicht aufgezeichnet oder gespeichert werden. Startet ha-airlock neu, bevor es wieder schreiben kann, kann die Anwendung ihren Zugriff zurückerhalten: Prüfe das Protokoll der App und sieh dir diese Liste nach einem Neustart an.","error.in_force.client_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.client_unknown":"Keine freigegebene Anwendung hat diese ID.","error.in_force.client_profiles":"Die Anwendung hat Freigaben mit verschiedenen Profilen; wähle eines davon.","error.in_force.entity_shape":"Das ist keine Entitäts-ID.","error.in_force.entity_unknown":"Home Assistant kennt diese Entität nicht.","error.names.kind":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.class":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.group":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.rules.not_in_force":"ha-airlock lehnt jeden Aufruf ab: Seine Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.too_long":"Die Regeln sind länger als {limit} Bytes.","error.rules.stale_draft":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Prüfe deine Änderungen erneut.","error.rules.stale":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Sieh sie dir erneut an.","error.rules.invalid":"Nichts geändert: Die Regeln sind nicht gültig.","error.rules.not_checked":"Nichts geändert: Die Änderungen wurden nicht gegen die geltenden Regeln geprüft. Prüfe sie erneut.","error.rules.loosen":"Nichts geändert: Die Änderungen lockern die Regeln. Prüfe sie und sieh dir zuerst an, was sie öffnen.","error.rules.shown_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.rules.in_order":"Nichts geändert: Die gespeicherten Regeln sind in Ordnung.","error.rules.broken":"Nichts geändert: Die gespeicherten Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.failed":"Die Regeln meldeten ein Problem.","error.restore.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.restore.not_pending":"Diese Wiederherstellung wurde bereits bestätigt, oder es folgte eine weitere. Lade die Seite neu.","error.restore.unrecorded":"Nicht bestätigt: Es konnte nicht aufgezeichnet werden. Prüfe das Protokoll der App.","app.restored.text":"Die Daten von ha-airlock stammen aus einem Backup ({time}). Der Zugriff aller Anwendungen wurde beendet: Gib die wieder frei, die du noch nutzt. Regeln, Audit-Log und ob Tool-Aufrufe angehalten sind, kommen aus dem Backup; prüfe die Regeln. Dieser Hinweis erscheint auch einmal nach dem Update von einer Version vor 0.112.0.","app.restored.log_begun":"Das Audit-Log von ha-airlock wurde beiseitegelegt oder entfernt, und ein neues wurde begonnen ({time}). Welche Anwendungen widerrufen waren, wusste nur das alte Log. Deshalb wurde der Zugriff aller Anwendungen beendet: Gib die wieder frei, die du noch nutzt. Jeder Tool-Aufruf wird abgelehnt, bis du die Regeln annimmst oder zurücksetzt, und der aufgezeichnete Verlauf von Entitäten von vor diesem Zeitpunkt wird nicht mehr herausgegeben.","app.restored.acknowledge":"Ich habe es geprüft","error.halt.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.halt.engaged_unrecorded":"Jetzt angehalten, aber das konnte nicht aufgezeichnet oder gespeichert werden: Ein Neustart kann es aufheben. Prüfe das Protokoll der App.","error.halt.release_unrecorded":"Weiter angehalten: Das Fortsetzen konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App und setze dann erneut fort.","error.halt.press_unrecorded":"Nicht angehalten, aber der Druck konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.preferences.language_unknown":"Wähle Englisch, Deutsch oder die Sprache des Browsers.","error.preferences.none":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.preferences.appearance_unknown":"Wähle hell, dunkel oder die Einstellung des Browsers.","error.preferences.unstored":"Die Wahl konnte nicht gespeichert werden. Prüfe das Protokoll der App.","error.filters.view":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.filters.name":"Ein gespeicherter Filter braucht einen Namen mit höchstens 64 Zeichen.","error.filters.query":"Der Filter ist zu lang oder keine Abfrage einer Liste.","error.filters.too_many":"Eine Liste behält höchstens 20 gespeicherte Filter. Entferne zuerst einen.","error.filters.unknown":"Es gibt keinen gespeicherten Filter mit diesem Namen.","error.session.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.session.invalid":"Es wurde keine Arbeitssitzung geöffnet: Wähle aus, was sie abdeckt, und bleib in den angebotenen Grenzen.","error.session.open":"Es wurde keine Arbeitssitzung geöffnet: Es ist schon eine offen.","error.session.unreviewed":"Es wurde keine Arbeitssitzung geöffnet: Sieh dir zuerst an, was die letzte geändert hat, und bestätige sie.","error.session.halted":"Es ist keine Arbeitssitzung offen: ha-airlock ist angehalten. Gib es zuerst wieder frei.","error.session.rules":"Es ist keine Arbeitssitzung offen: Die Regeln sind nicht in Ordnung oder wurden gerade geändert.","error.session.client":"Es ist keine Arbeitssitzung offen: Die Anwendung ist nicht mit dem Profil local freigegeben.","error.session.unrecorded":"Es wurde keine Arbeitssitzung geöffnet: Sie konnte nicht aufgezeichnet werden. Prüfe das Protokoll der App.","error.session.gone":"Diese Arbeitssitzung ist schon beendet.","error.session.end_unrecorded":"Die Arbeitssitzung ist beendet, das konnte aber nicht aufgezeichnet werden. Prüfe das Protokoll der App.","error.session.not_pending":"Diese Arbeitssitzung wartet nicht auf eine Bestätigung. Lade die Seite neu.","error.session.review_unrecorded":"Nicht bestätigt: Es konnte nicht aufgezeichnet werden. Prüfe das Protokoll der App.","error.what_if.shape":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.what_if.tool_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.what_if.arguments_not_object":"Die Argumente müssen ein JSON-Objekt sein.","notice.not_confined":"ha-airlock läuft ohne sein AppArmor-Profil (der Kernel meldet: {label}). Das Profil hält den Server, sollte er übernommen werden, davon ab, außerhalb seines Datenordners zu schreiben und Programme auszuführen. Prüfe, ob AppArmor auf dem Host aktiv und der Schutzmodus der App eingeschaltet ist.","notice.policy_file":"Die Richtliniendatei {path} wird nicht mehr gelesen: Die Regeln auf dieser Seite entscheiden, was eine Anwendung darf. Entferne die Datei, sobald deine Regeln stehen.","notice.audit_size":"Das Audit-Protokoll belegt {mib} MiB. Alte Einträge werden nie von selbst entfernt: Entferne die ältesten Dateien unter Aktivität, Audit-Protokoll, sobald du sie nicht mehr brauchst.","notice.disk_free":"Auf dem Datenträger mit den Daten der App sind nur noch {mib} MiB frei. Läuft er voll, nimmt das Audit-Protokoll keine Einträge mehr auf, und jeder Aufruf wird abgelehnt. Schaffe Platz oder entferne die ältesten Dateien des Audit-Protokolls unter Aktivität, Audit-Protokoll.","stop.unauthenticated":"der Aufrufer ist nicht angemeldet","stop.halted":"ha-airlock ist angehalten","stop.rate_limited":"die Anwendung hat zu viele Aufrufe gesendet","stop.rules_broken":"die Regeln sind nicht die zuletzt aufgezeichneten","stop.unknown_tool":"dieses Tool gibt es nicht","stop.undeclared_change":"das Tool erklärt nicht, was es ändert","stop.restored_entry":"Home Assistant hat der Neuanlage zurückgegeben, was es von einem gelöschten Objekt behielt, oder sie konnte nicht zurückgelesen werden","stop.undeclared_action":"das Tool erklärt nicht, was es tut","stop.remote_profile":"steht nur einer Anwendung mit dem Profil local offen","stop.undeclared_endpoint":"das Tool wollte Home Assistant eine Anfrage senden, die es nicht erklärt","stop.undeclared_subjects":"das Tool erklärt nicht, worum es geht","stop.own_app_unknown":"die eigenen Entitäten der App lassen sich nicht unterscheiden","stop.own_app":"die Entität gehört zur App von ha-airlock selbst","stop.forwards":"die Entität wirkt beim Steuern auf andere Entitäten","stop.hassio_entity":"die Entität gehört zur Integration hassio, die Apps startet und stoppt","stop.lineage_unknown":"es wird kein Protokoll entfernter Entitäten geführt, daher ist der Verlauf einer entfernten Entität nicht von dem dieser zu unterscheiden","stop.unregistered":"die Entität hat keinen Eintrag in der Entitäten-Registry von Home Assistant, daher ist nicht lesbar, worauf sie wirkt","stop.invalid_arguments":"die Argumente sind nicht gültig","stop.unresolved":"die Betroffenen konnten nicht gelesen werden","stop.shape_mismatch":"das Ergebnis hat nicht die erklärte Form","stop.filtered":"die Regeln haben Einträge der Liste ausgelassen","stop.too_large":"die Änderung ist zu groß, um sie dem Besitzer vorzulegen","stop.rule_label":"die Änderung betrifft ein Label, das die Regeln des Besitzers nennen, oder ein Label oder ein Bereich, den sie nennen, fehlt in Home Assistant oder lässt sich nicht prüfen","stop.content_unchecked":"ha-airlock kann nicht lesen, was diese Konfiguration tun würde","stop.never_service":"es ruft einen Dienst auf, den ha-airlock nie aufruft, was auch immer die Regeln sagen","stop.content_refused":"die Konfiguration enthält etwas, das ha-airlock nicht schreibt","stop.presence":"die Entität sagt, wo jemand ist: steht nur einer Anwendung mit dem Profil local offen","stop.secret_state":"die Entität ist ein Text im Passwortmodus oder nicht sicher im Textmodus: ihren Zustand, ein Passwort, liest keine Anwendung","stop.lock_minimum":"die Konfiguration nennt ein Schloss, eine Alarmanlage, ein Garagen-, Tür- oder Tor-Cover, ein Gasventil, eine Einstellung oder einen Knopf eines Geräts, das eines davon hat, oder einen Text im Passwortmodus","stop.unsupported":"die Entität nennt die Funktion nicht, die der Dienst braucht, Home Assistant würde ihn ablehnen","stop.unknown_entity":"die Konfiguration nennt eine Entität, die Home Assistant nicht kennt","stop.undo":"ein Rückgängigmachen","stop.forget":"ein Vergessen","written.note":"Szenen, Skripte, Automationen und Dashboards, die ha-airlock geschrieben hat und die noch stehen, jeweils gegen die geltenden Regeln geprüft, wie ein erneutes Schreiben geprüft würde. „Nicht mehr erlaubt“ ändert nichts in Home Assistant: Was geschrieben wurde, wirkt weiter, bis du es rückgängig machst oder änderst.","written.empty":"ha-airlock hat keine Szene, kein Skript und keine Automation geschrieben, die noch steht.","written.title":"{kind} {what}","written.title_named":"{kind} „{name}“ ({what})","written.state.allowed":"von den geltenden Regeln erlaubt","written.state.flagged":"nicht mehr erlaubt: die geltenden Regeln würden es verweigern","written.state.undecided":"nicht entschieden","written.denied":"verweigert durch {rules}","written.no_rule":"keine Regel erlaubt es","written.at":"bei {place}","written.object_unknown":"Seine Entität ist nie bekannt geworden; sein Inhalt wurde entschieden, das Objekt selbst nicht.","written.changed_since":"In Home Assistant geändert, seit ha-airlock es geschrieben hat; ein Rückgängigmachen würde verweigert.","written.details":"Wie geschrieben und wie es jetzt ist","written.column.written":"Wie geschrieben","written.column.now":"Jetzt","written.load":"Erneut prüfen","written.changed_since_fields":"In Home Assistant geändert, seit ha-airlock es geschrieben hat (Felder: {fields}); ein Rückgängigmachen würde verweigert.","written.flagged_count":"{count} nicht mehr erlaubt","opened.note":"Entitäten, die eine Änderung in Home Assistant (eine neue Entität, ein Wechsel in einen Bereich, ein Label) einer Anwendung unter den geltenden Regeln geöffnet hat; bestätige jede, sobald du sie angesehen hast.","opened.load":"Erneut lesen","opened.acknowledge":"Bestätigen","opened.acknowledge_all":"Alle angezeigten bestätigen","opened.done":"Bestätigt: {count}.","opened.new":"neu","opened.rules":"Regeln: {rules}","opened.skipped.one":"{count} Entität konnte nicht verglichen werden: Home Assistant kennt ihren Bereich oder ihr Gerät nicht.","opened.skipped.other":"{count} Entitäten konnten nicht verglichen werden: Home Assistant kennt ihren Bereich oder ihr Gerät nicht.","opened.empty":"Keine Änderung in Home Assistant hat etwas geöffnet.","opened.empty_since":"Keine Änderung in Home Assistant hat etwas geöffnet seit","opened.since":"seit","opened.state.title":"Die Register von Home Assistant werden nicht beobachtet","opened.state.starting":"Noch nicht gelesen: Was eine Änderung in Home Assistant geöffnet hat, ist noch nicht bekannt.","opened.state.behind":"Die Verbindung zu Home Assistant ist unterbrochen; eine Änderung kann unbemerkt geblieben sein","opened.state.unreadable":"Die Register von Home Assistant können nicht gelesen werden; eine Änderung kann unbemerkt geblieben sein.","stop.client_unknown":"die Anwendung, die es geschrieben hat, ist nicht mehr zugelassen","label.named":"„{name}“","label.effect.allow":"Erlauben","label.effect.ask":"Nachfragen","label.effect.deny":"Ablehnen","label.class.read":"Lesen","label.class.control":"Steuern","label.class.diagnose":"Diagnose","label.class.files":"Konfigurationsdateien lesen","label.class.configure":"{kinds} ändern","label.class.system:backup":"Backup starten","label.class.system:restart":"Home Assistant Core neu starten","label.class.system:app":"Eine App starten, stoppen oder neu starten","label.class.system:update":"Ein Update einer App oder von Core installieren","label.kind.helper":"Helfer","label.kind.area":"Bereich","label.kind.label":"Label","label.kind.entity":"Entität","label.kind.scene":"Szene","label.kind.script":"Skript","label.kind.automation":"Automation","label.kind.dashboard":"Dashboard","label.kinds.helper":"Helfer","label.kinds.area":"Bereiche","label.kinds.label":"Labels","label.kinds.entity":"Entitäten","label.kinds.scene":"Szenen","label.kinds.script":"Skripte","label.kinds.automation":"Automationen","label.kinds.dashboard":"Dashboards","label.event.tool_call":"Tool-Aufruf","label.event.client_approved":"Anwendung freigegeben","label.event.client_denied":"Anwendung abgelehnt","label.event.action_approved":"Aufruf freigegeben","label.event.action_denied":"Aufruf abgelehnt","label.event.action_expired":"Freigabe abgelaufen","label.event.action_withdrawn":"Freigabe zurückgezogen","label.event.kill_switch":"Anhalten","label.event.grant_issued":"Zugriff erteilt","label.event.grant_revoked":"Zugriff widerrufen","label.event.registry_opened":"Durch eine Änderung in Home Assistant geöffnet","label.event.registry_acknowledged":"Öffnung bestätigt","label.event.registry_baseline":"Ausgangsstand der Register erfasst","label.event.rules":"Regeln","label.event.segment_closed":"Datei des Audit-Logs geschlossen","label.event.segment_opened":"Nächste Datei des Audit-Logs","label.event.carried":"Übernommener Eintrag","label.event.segments_missing":"Dateien des Audit-Logs fehlen","label.event.segments_removed":"Dateien des Audit-Logs entfernt","label.event.change_undone":"Änderung rückgängig gemacht","label.event.change_not_undone":"Änderung nicht rückgängig gemacht","label.event.change_forgotten":"Objekt vergessen","label.event.change_not_forgotten":"Objekt nicht vergessen","label.event.change_undo_failed":"Rückgängig machen fehlgeschlagen","label.event.provisioning":"Anlegen des eigenen Benutzers","label.event.outcome_unknown":"Ausgang unbekannt","label.event.data_restored":"Daten wiederhergestellt oder Audit-Log neu begonnen","label.announced.tool_call":"Tool-Aufruf angekündigt","label.announced.change_undone":"Rückgängigmachen angekündigt","label.announced.change_forgotten":"Vergessen angekündigt","label.announced.provisioning":"Anlegen des eigenen Benutzers angekündigt","label.announced_as":"Angekündigt: {event}","label.decision.denied":"abgelehnt","label.decision.approved":"freigegeben","label.decision.expired":"abgelaufen","label.decision.withdrawn":"zurückgezogen","label.decision.engaged":"angehalten","label.decision.released":"fortgesetzt","label.decision.filtered":"gefiltert","label.decision.undo":"rückgängig gemacht","label.decision.forget":"vergessen","label.decision.bootstrap":"erster Start","label.decision.created":"erstellt","label.decision.applied":"angewendet","label.decision.accepted":"akzeptiert","label.decision.reset":"zurückgesetzt","label.decision.profile":"Profil {profile}","preset.read-everything.name":"Alles lesen","preset.read-everything.description":"Jede Anwendung mit dem Profil local liest jede Entität und diagnostiziert das System. Wird das Lesen einer Entität abgelehnt, steht ihr Name trotzdem im freien Text einer Diagnose.","preset.control-lights-and-switches.name":"Lichter und Schalter steuern","preset.control-lights-and-switches.description":"Jede Anwendung mit dem Profil local schaltet jedes Licht und jeden Schalter, ohne nachzufragen.","preset.configure-helpers.name":"Helfer ändern","preset.configure-helpers.description":"Jede Anwendung mit dem Profil local darf eine Änderung an einem Helfer vorschlagen; jede braucht deine Freigabe.","session.title":"Arbeitssitzung","session.about":"In einer Arbeitssitzung tut eine Anwendung, was du hier auswählst, ohne dich jedes Mal zu fragen. Die Regeln entscheiden weiter über jeden Aufruf, alles wird aufgezeichnet, und danach siehst du, was getan wurde, und kannst die Änderungen rückgängig machen.","session.choose":"Anwendung wählen","session.no_client":"Keine Anwendung ist mit dem Profil local freigegeben, also gibt es keine, für die du eine Arbeitssitzung öffnen könntest.","session.scope.registries":"Helfer, Bereiche, Labels und Namen","session.scope.registries.about":"Anlegen und ändern; löschen nur, was die Arbeitssitzung angelegt hat.","session.scope.dashboards":"Dashboards","session.scope.dashboards.about":"Anlegen und ändern; löschen nur, was die Arbeitssitzung angelegt hat.","session.scope.acting":"Szenen, Skripte und Automationen","session.scope.acting.about":"Anlegen; ändern und löschen, was die Arbeitssitzung angelegt hat. Sie wirken weiter, wenn sie beendet ist. Das Ausführen wartet weiter auf dich.","session.scope.existing":"Auch vorhandene Szenen, Skripte und Automationen","session.scope.existing.about":"Ändern und löschen, was schon da war. Eine fehlgeleitete Anwendung kann eine Automation wirkungslos machen, die dein Zuhause schützt, und du siehst es erst danach.","session.scope.backup":"Ein Backup","session.scope.backup.about":"Einmal ein Backup mit den in Home Assistant gespeicherten Einstellungen anlegen.","session.scope.control":"Schalten, wo deine Regeln nachfragen","session.scope.control.about":"Eine Entität direkt steuern, ohne dich zu fragen. Es wirkt sofort und lässt sich nicht rückgängig machen.","session.scope.apps.one":"Apps starten, stoppen und neu starten: {count} gewählt","session.scope.apps.other":"Apps starten, stoppen und neu starten: {count} gewählt","session.scope.apps.about":"Höchstens 10-mal, nur die hier gewählten Apps. Es lässt sich nicht rückgängig machen.","session.scope.apps_named":"Starten und Stoppen von {apps}","session.no_apps":"Home Assistant nennt keine App.","session.still_asks":"Das wartet weiter auf dich: Schlösser, Alarmanlagen und Ähnliches; Updates und ein Neustart von Home Assistant; das Ausführen von Szenen, Skripten und Automationen; ein Skript oder eine Automation, die eine Nachricht sendet oder eine Entität verwendet, bei der deine Regeln nachfragen; das Löschen von allem anderen, was schon da war; und jede Änderung, die ändern könnte, was deine Regeln entscheiden.","session.label.minutes":"Minuten (höchstens {max})","session.label.writes":"Aufrufe (höchstens {max})","session.label.scope":"Umfasst","session.label.opened":"Geöffnet","session.label.until":"Endet spätestens","session.label.ended":"Beendet","session.label.used":"Aufrufe","session.label.refused":"Abgelehnte Aufrufe","session.used_of":"{used} von {writes}","session.idle.one":"oder in {count} Minute ohne weiteren Aufruf","session.idle.other":"oder in {count} Minuten ohne weiteren Aufruf","session.changes":"Was sie bisher getan hat, Neuestes zuerst:","session.no_changes":"Es wurde nichts getan.","session.label.automations":"Neue Automationen (höchstens {max})","session.label.existing":"Vorhandene geändert oder gelöscht (höchstens {max})","session.used.automations":"{used} von {max} neuen Automationen","session.used.existing":"{used} von {max} vorhandenen","session.acts_unread":"Was diese Arbeitssitzung außer diesen Änderungen getan hat, ließ sich nicht lesen. Sieh im Audit-Protokoll nach, bevor du sie bestätigst.","session.made.acting":"Was von selbst wirkt: Szenen, Skripte und Automationen","session.made.quiet":"Was sonst geändert wurde","session.made.acts":"Was sich nicht rückgängig machen lässt","session.act.done":"Ausgeführt","session.act.open":"Noch nicht fertig, oder der Ausgang ist nicht bekannt","session.button.open":"Arbeitssitzung öffnen","session.button.end":"Jetzt beenden","session.button.acknowledge":"Ich habe es angesehen","session.button.undo":"Alles rückgängig machen","session.button.undo_confirm":"Ja, alles rückgängig machen","session.button.busy":"Läuft …","session.undo_confirm":"Jede Änderung dieser Arbeitssitzung wird rückgängig gemacht, Neuestes zuerst. Was seitdem geändert wurde, bleibt, wie es ist, ebenso, was sich nicht rückgängig machen lässt.","session.undone.one":"{count} Änderung rückgängig gemacht.","session.undone.other":"{count} Änderungen rückgängig gemacht.","session.undone_differs.one":"Bei {count} davon hat Home Assistant nicht alles zurückgegeben; das Audit-Protokoll sagt, was.","session.undone_differs.other":"Bei {count} davon hat Home Assistant nicht alles zurückgegeben; das Audit-Protokoll sagt, was.","session.undone_left.one":"{count} wurde nicht rückgängig gemacht; mach sie einzeln rückgängig, um zu sehen, warum.","session.undone_left.other":"{count} wurden nicht rückgängig gemacht; mach eine einzeln rückgängig, um zu sehen, warum.","session.acknowledged":"Erledigt. Du kannst eine weitere Arbeitssitzung öffnen.","session.review.about":"Diese Arbeitssitzung ist beendet. Sieh dir an, was sie getan hat; du kannst jede Änderung einzeln oder alle rückgängig machen. Eine weitere lässt sich erst öffnen, wenn du diese bestätigt hast.","session.bar.title":"Eine Arbeitssitzung ist offen","session.bar":"{application}: {scope}. Noch {minutes} Min., noch {writes} Aufrufe möglich.","session.bar.not_current":"Nicht aktuell; zuletzt gelesen:","session.bar.link":"Anzeigen","session.bar.review":"Eine Arbeitssitzung ist beendet und wartet darauf, dass du dir ansiehst, was sie geändert hat.","session.reason.time":"Die Zeit war um.","session.reason.idle":"Es wurde zu lange nichts getan.","session.reason.clock":"Die Uhr wurde zurückgestellt.","session.reason.administrator":"Ein Administrator hat sie beendet.","session.reason.denied":"Ein Administrator hat einen Aufruf der Anwendung abgelehnt.","session.reason.refused":"Zu viele Aufrufe der Anwendung wurden abgelehnt.","session.reason.kill_switch":"ha-airlock wurde angehalten.","session.reason.rules":"Die Regeln wurden geändert.","session.reason.revoked":"Der Zugriff der Anwendung wurde widerrufen.","session.reason.profile":"Die Anwendung hat ein anderes Profil bekommen.","session.reason.restart":"ha-airlock wurde neu gestartet.","label.event.session_opened":"Arbeitssitzung geöffnet","label.event.session_ended":"Arbeitssitzung beendet","label.event.session_reviewed":"Arbeitssitzung bestätigt","audit.label.session":"Arbeitssitzung","changes.in_session":"in einer Arbeitssitzung","what_if.outcome.in_session":"Läuft: Die offene Arbeitssitzung deckt es ab."};var yt={"common.cancel":"Cancel","common.sending":"Sending …","common.approve":"Approve","common.deny":"Deny","common.by":"by {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Field","common.label.application":"Application","common.label.tool":"Tool","common.label.profile":"Profile","common.label.rules":"Rules","common.label.area":"Area","common.label.entity":"Entity","common.label.app":"App","common.label.waiting_since":"Waiting since","common.error.status":"The server answered {status}.","app.card.approvals":"Waiting for your approval","app.card.clients":"Applications","app.card.rules":"Rules","app.card.in_force":"What an application may do","app.card.what_if":"Test a call","app.card.written":"Written to Home Assistant","app.card.changes":"Configuration changes","app.card.audit":"Audit log","app.label.state":"State","app.label.version":"Version","app.label.rules_broken":"Rules broken","app.label.rules_checksum":"Checksum of the rules","app.label.page":"Checksum of the page","app.label.confinement":"AppArmor","app.confinement.unknown":"unknown","app.label.language":"Language","app.language.browser":"As the browser","app.language.en":"English","app.language.de":"Deutsch","app.label.appearance":"Appearance","app.appearance.browser":"As the browser","app.appearance.light":"Light","app.appearance.dark":"Dark","app.state.halted":"Halted: every tool call is refused","app.state.running":"Running","app.state.not_current":"Not current; last read: {state}","app.button.halt":"Halt all tool calls","app.button.release":"Release","app.button.release_confirm":"Press again to release: tools run again","app.notice.flagged.one":"{count} item ha-airlock wrote is no longer allowed by the rules in force. It still runs until you undo or change it.","app.notice.flagged.other":"{count} items ha-airlock wrote are no longer allowed by the rules in force. They still run until you undo or change them.","app.notice.flagged_link":"Show them","app.notice.room_link":"To the audit log","nav.label":"Areas of ha-airlock","nav.overview":"Overview","nav.approvals":"Approvals","nav.activity":"Activity","nav.rules":"Rules","nav.access":"Access","nav.applications":"Applications","nav.settings":"Settings","nav.badge.draft":"not applied","overview.waiting.one":"call waits for your approval","overview.waiting.other":"calls wait for your approval","overview.flagged.one":"of {total} written items is no longer allowed","overview.flagged.other":"of {total} written items are no longer allowed","overview.calls.one":"tool call recorded","overview.calls.other":"tool calls recorded","overview.denied.one":"tool call denied by the rules","overview.denied.other":"tool calls denied by the rules","overview.rules.one":"rule in force","overview.rules.other":"rules in force","overview.latest":"Latest records","overview.to_activity":"All activity","list.search":"Search","list.loading":"Loading …","list.value.none":"(none)","list.facet.none":"No values.","list.facet.cut.one":"{count} more value; use the search to find its entries.","list.facet.cut.other":"{count} more values; use the search to find their entries.","list.facet.rule":"Rule","list.facet.kind":"Kind","list.facet.state":"State","list.filter.remove":"Remove this filter","list.filter.clear":"Clear all filters","list.saved.label":"Saved:","list.saved.delete":"Delete the saved filter {name}","list.saved.name":"Name of the filter","list.saved.store":"Save","list.saved.save":"Save this filter","list.empty_filtered":"Nothing matches the filter.","list.empty_more":"Nothing on this page; older entries may match.","list.empty_older":"Nothing older.","list.count":"{from}–{to} of {total}","list.newer":"Newer","list.older":"Older","list.page_size":"Entries per page","list.per_page":"{count} per page","list.change_state.made":"made","list.change_state.failed":"not made","list.change_state.undone":"undone","list.change_state.forgotten":"forgotten","list.change_state.unconfirmed":"not confirmed","list.change_state.restored":"deleted entry given back","audit.label.arguments":"Arguments","audit.label.duration":"Duration","audit.label.diff":"Change","audit.label.files":"Configuration files","audit.file.read":"read {path}: {bytes} bytes, {redactions} values redacted","audit.file.list":"listed {path}: {shown} shown, {hidden} hidden by the floor","audit.file.root":"the configuration folder","audit.label.rules_hash":"Checksum of the rules","audit.label.hash":"Checksum of the record","in_force.facet.effect":"Effect","in_force.label.class":"Type of access","in_force.label.group":"Group by","in_force.group.area":"area","in_force.group.domain":"domain","in_force.group.none":"no grouping","in_force.group.no_area":"No area","cell.no_rule":"no rule","cell.raised":"raised","cell.by_content":"and by what it does, at the call","cell.stop":"stop: {stop}","audit.broken.title":"The audit log is not intact.","audit.broken.detail":"{reason}. The records below are the ones before the break.","audit.intact.one":"The log is complete and unchanged ({count} record checked).","audit.intact.other":"The log is complete and unchanged ({count} records checked).","audit.note":"Times are shown in this browser's time zone; point at one to see it in UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in full.","audit.intact_part.one":"The record read for this page is unchanged ({count} record checked, {first} to {last}).","audit.intact_part.other":"The records read for this page are complete and unchanged ({count} records checked, {first} to {last}).","audit.count":"{shown} shown, {total} match in the records {first} to {last}","audit.segments.one":"The log is kept in {count} file","audit.segments.other":"The log is kept in {count} files","audit.segments.note":"A file that has grown is closed and the log goes on in the next. What is still in force, such as the rules, a halt and ended approvals, is carried over, so nothing changes when an old file is gone. All closed files are checked once after each start.","audit.segments.wrong":"A file of the audit log is broken or gone.","audit.segments.records":"Records {first} to {last}","audit.segments.from":"Records from {first}","audit.segments.size":"{size} MiB","audit.segments.active":"in use, checked","audit.segments.unchecked":"not checked yet since the start","audit.segments.verified":"checked, unchanged","audit.segments.broken":"not intact","audit.segments.missing":"gone, and no record says who removed it","audit.segments.removed":"removed by {by}, see record {record}","audit.segments.gone_before":"Records {first} to {last} were missing before","audit.remove.button":"Remove up to here","audit.remove.confirm":"All files up to record {last} are deleted for good, with every record in them. What is still in force stays, and the removal is recorded with your user ID. Copy the files first if you may need them: they can still be checked on their own.","audit.remove.button_confirm":"Delete these files","audit.remove.done":"The files up to record {last} were removed.","audit.label.carried":"Carried over","audit.column.event":"Event","audit.column.result":"Result","audit.filter.writes_once":"Each write once","audit.empty":"Nothing is recorded yet.","audit.empty_part":'No match in the files searched, records {first} to {last}. Older files may hold one: go on with "Older".',"audit.empty_part_none":'No record could be read for this page. Older files may hold a match: go on with "Older".',"audit.empty_broken":"Nothing found before the break; what comes after it was not searched.","audit.omitted":"{count} omitted","audit.omitted_by.rules":"{count} by the rules","audit.omitted_by.removed":"{count} removed since","audit.omitted_by.secret_state":"{count} password","audit.omitted_by.presence":"{count} where someone is","audit.omitted_by.unregistered":"{count} not registered","audit.omitted_by.no_entity":"{count} about no entity","audit.omitted_by.cut":"{count} from before the entity of today","audit.omitted_by.own_app":"{count} own App","audit.omitted_by.unplaced":"{count} in an unknown area or device","audit.duration":"{ms} ms","audit.label.decision":"Decision","audit.label.tool":"Tool","audit.label.outcome":"Outcome","audit.label.announced":"Announced as","audit.label.announced_arguments":"Announced arguments","audit.pair.record":"Record {seq}","audit.pair.record_event":"Record {seq}: {event}","audit.pair.none":"None recorded yet.","audit.mark.announced":"outcome in record {seq}","audit.mark.open":"no outcome yet","audit.mark.unknown":"outcome not known","audit.mark.outcome":"announced as record {seq}","audit.unknown.title":"A write's outcome is not known.","audit.unknown.one":"{count} write was announced and its outcome is not known: Home Assistant did not answer or reported an error while it ran, or the server stopped before it could record it. Check in Home Assistant whether it was made.","audit.unknown.other":"{count} writes were announced and their outcome is not known: Home Assistant did not answer or reported an error while it ran, or the server stopped before it could record them. Check in Home Assistant whether they were made.","audit.unknown.link":"Show these records","audit.open.one":"{count} write is announced and has no outcome yet: record {records}.","audit.open.other":"{count} writes are announced and have no outcome yet: records {records}.","changes.done":"Undone. The object is as it was before the change.","changes.done_differs":"Undone. Home Assistant did not give back: {fields}.","changes.kept.title":"Kept by Home Assistant, given back on undo","changes.kept.unrecorded":"What Home Assistant kept beside this object, such as its labels and its area, was not recorded with this deletion. Check them after an undo.","changes.kept.column.value":"Value","changes.referrers.title":"Refers to it (not changed)","changes.referrers.none":"Nothing refers to it.","changes.empty":"No configuration was changed through ha-airlock.","changes.cut.one":"{count} change that could have been undone is no longer kept: a newer change took its place. It went on {time}.","changes.cut.other":"{count} changes that could have been undone are no longer kept: newer changes took their places. The last went on {time}.","changes.note":`Times are shown in this browser's time zone; point at one to see it in UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.`,"changes.title.created":"Created {what}","changes.title.deleted":"Deleted {what}","changes.title.changed":"Changed {what}","changes.title.created_named":'{kind} "{name}" created ({object})',"changes.title.deleted_named":'{kind} "{name}" deleted ({object})',"changes.title.changed_named":'{kind} "{name}" changed ({object})',"changes.title.renamed":'{kind} "{before}" → "{after}" changed ({object})',"changes.not_made":"— not made: {reason}","changes.unconfirmed":"— written, but not confirmed: {reason}","changes.restored":"— Home Assistant gave it what it kept of a deleted object, and it could not be taken back: {reason}","changes.undone":"— undone","changes.forgotten":"— forgotten","changes.details":"Before and after","changes.column.before":"Before","changes.column.after":"After","changes.button.undo":"Undo","changes.button.undoing":"Undoing …","changes.button.undo_confirm":"Confirm undo","changes.button.forget":"Forget","changes.button.forgetting":"Forgetting …","changes.button.forget_confirm":"Confirm forget","changes.forget.confirm":"Home Assistant no longer holds {what}. Forgetting it writes nothing to Home Assistant: the object leaves the card of what ha-airlock wrote, its changes stay here, shown as forgotten, and can no longer be undone. If it comes back, from a backup say, it is not listed again.","changes.forget.done":"Forgotten: {what}.","changes.undo.deletes":"Undo deletes this in Home Assistant: {what}.","changes.undo.restores":"Undo puts this back in Home Assistant as it was before the change: {what}.","changes.undo.empties":"Undo leaves this in Home Assistant without views: {what}. Before the change Home Assistant held no configuration for it and showed one it generated; undo does not bring that back.","changes.check.unchecked":"Could not be checked against Home Assistant; the undo checks again when pressed.","changes.check.not_undoable":"Not offered for undo: this server cannot take this change back.","changes.check.rule_label":"Not offered for undo: the object is a label the owner's rules name.","changes.check.in_use":"Not offered for undo: the object is still in use.","changes.check.gone":"Not offered for undo: Home Assistant does not find the object any more.","changes.check.forgotten":"Not offered for undo: the object was forgotten.","changes.check.rules_unread":"Not offered for undo: the owner's rules cannot be read, so no label is changed back.","changes.check.changed_since":"Not offered for undo: the object has changed in Home Assistant since.","changes.check.expired":"Not offered for undo: Home Assistant no longer keeps what belonged to the deleted object. Its configuration is shown above and can be created again by hand.","approvals.done.approved":"Approved. The call runs now if the application is still waiting, otherwise when it repeats the call.","approvals.done.denied":"Denied. The call does not run.","approvals.empty":"No call is waiting.","approvals.label.state_now":"State now","approvals.label.decided_by":"Decided by","approvals.use.control":"to switch it","approvals.use.notify":"to send it a message","approvals.use.read":"to read it","approvals.label.source":"Source","approvals.source_unlisted":"sets what its own list does not allow (a source or a sound mode the player does not list, options other than the helper's), or its list cannot be read","approvals.state_unknown":"not known","approvals.swatch":"The colour {colour}","approvals.verb.creates":"Creates","approvals.verb.deletes":"Deletes","approvals.verb.changes":"Changes","approvals.label.requested_by":"Requested by","approvals.label.arguments":"Arguments","approvals.column.now":"Now","approvals.column.after":"After","approvals.note.creation":"This object is new: every value in the table was chosen by the application.","approvals.note.deletion":'The column "Now" was read from Home Assistant by ha-airlock. If the object changes before the call runs, the approval does not apply.',"approvals.note.update":'The column "Now" was read from Home Assistant by ha-airlock; the column "After" is what the application asks for. If the object changes before the call runs, the approval does not apply.',"approvals.note.summary":"The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for exactly this call, once.","approvals.title.system":"A system action","approvals.note.system":"It acts on Home Assistant as a whole and cannot be undone: ha-airlock keeps no record of the state before it, and the page has no undo for it.","clients.done.approved":"Approved with the profile {profile}. The application continues on its own.","clients.done.denied":"Denied. The application is told so.","clients.done.revoked":"Access revoked. The application has no access any more.","clients.waiting.heading":"Waiting for your approval","clients.waiting.empty":"No application is waiting.","clients.label.identified_by":"Identified by","clients.label.answer_to":"Answer goes to","clients.loopback":"— an address on the computer running the application. Any program on that computer can claim to be this application.","clients.note.approve_only":"Approve only if you started this yourself just now and the code above is the one your browser shows.","clients.profile.choose":"choose …","clients.note.remote":"An application of the profile remote reads and controls only what a rule naming it or the profile remote opens. Whatever a rule says, it never changes configuration, starts a system action or reads Home Assistant's files, raw logs or the diagnoses whose text can name where someone is; it never reads an entity that tells where someone is, never controls a lock, an alarm panel, a garage, door or gate cover, a gas valve, a setting or a button of a device that holds one or a text in password mode, and its results lose the attributes that tell where someone is.","clients.unopened":"No rule names this application or the profile remote: every call it makes is refused.","clients.approved.heading":"Approved","clients.approved.empty":"No application is approved.","clients.label.approved":"Approved","clients.label.last_used":"Last used","clients.revoke.confirm":"Revoke this access? The application loses its access at once.","clients.button.revoke":"Revoke","clients.button.revoke_access":"Revoke access","rules.summary":"{name} ({id}): {classes} – {effect}, for {whom}; selects {selects}","rules.summary.off":"{summary}, switched off","rules.whom.client":"application {client}","rules.whom.clients":"applications {client}","rules.whom.profile":"profile {profile}","rules.whom.profiles":"profiles {profile}","rules.whom.every":"every local application","rules.done.applied.one":"Applied: {count} rule is in force, recorded in the audit log.","rules.done.applied.other":"Applied: {count} rules are in force, recorded in the audit log.","rules.done.accepted":"Accepted: the stored rules are in force again, and your acceptance is recorded.","rules.done.reset":'Reset: the only rule is "{name}", and the reset is recorded.',"rules.preset.not_json":"The rules as text are not JSON; correct them before adding a preset.","rules.preset.no_list":"The rules as text hold no list of rules; correct them before adding a preset.","rules.preset.added":'"{name}" is added to your changes. Check them to see what they change, then apply them.',"rules.broken.title":"Every tool call is refused.","rules.broken.acceptable":"Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.","rules.button.accept":"Accept these rules","rules.button.accept_confirm":"Press again to accept: these rules decide every call","rules.broken.unusable":"The stored file cannot be used, so it cannot be accepted. It reads:","rules.button.reset":'Reset to "{name}"',"rules.button.reset_confirm":'Press again to reset: only "{name}" stays',"rules.in_force.one":"{count} rule is in force. It decides every tool call; a call it does not match is refused, and a list leaves out what it does not allow. A configuration change always needs your approval, of the call itself or by a work session.","rules.in_force.other":"{count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always needs your approval, of the call itself or by a work session.","rules.label.draft":"Rules as text (JSON)","rules.button.check":"Check","rules.button.apply":"Apply","rules.button.apply_confirm":"Press again to apply: this loosens the rules","rules.button.discard":"Discard changes","rules.button.reread":"Read the rules again","rules.note.apply":"Apply is offered once the changes are checked, and only for what was checked. Checksum of the rules in force:","rules.invalid":"The changes cannot be applied: {error}","rules.checked.heading":"What applying changes","rules.checked.edited":"The rules were edited after the check. Check them again.","rules.checked.stale":"The rules in force changed since this page read them. Discard your changes or copy them, and start from the rules in force.","rules.checked.loosens":"These changes loosen the rules: they let calls run that are refused or wait now.","rules.checked.none":"No rule changes.","rules.checked.added":"Added:","rules.checked.removed":"Removed:","rules.checked.changed":"Changed:","rules.checked.line_loosens":"— loosens","rules.effects.unread":"What they change for each entity could not be read: Home Assistant could not be read: {reason}. The rules above are compared all the same.","rules.effects.none":"For the approved applications, no entity is decided otherwise.","rules.effects.some":"For the approved applications, these entities are decided otherwise:","rules.effects.column.class":"Type of access","rules.effects.column.from":"From","rules.effects.column.to":"To","rules.effects.column.entities":"Entities","rules.effects.more":"{count}: {examples} and {more} more","rules.effects.note":"Tools that name no entity are compared by the rules above only.","rules.written.some":"What ha-airlock wrote that these changes decide otherwise:","rules.written.none":"Nothing ha-airlock wrote is decided otherwise by these changes.","rules.written.unread":"What ha-airlock wrote could not be decided under these changes: Home Assistant could not be read: {reason}. Whether they decide it otherwise is not known.","rules.written.state.allowed":"allowed","rules.written.state.flagged":"no longer allowed","rules.written.state.undecided":"not decided","rules.written.undecided":"could not be decided: {reason}","rules.written.rules":"rules: {rules}","rules.presets.heading":"Presets","rules.presets.note":"A preset is added to your changes; check and apply them to put it in force.","rules.presets.add":"Add","rules.mode.label":"How the rules are edited","rules.mode.form":"Form","rules.mode.text":"Text","rules.button.new":"New rule","rules.bar.label":"Changes not applied","rules.bar.draft":"not applied","rules.bar.none":"No pending changes.","rules.bar.text_only":"The rules as text are not a rule set the form can read; check them to see why.","rules.bar.summary.one":"{count} rule added or changed, {removed} removed","rules.bar.summary.other":"{count} rules added or changed, {removed} removed","rules.filter.search":"Search: name, id, area, label …","rules.filter.effect":"Effect","rules.filter.effect_all":"Every effect","rules.filter.class":"Type of access","rules.filter.class_all":"Every type of access","rules.filter.changed":"Only what is not applied","rules.filter.count.one":"{shown} of {count} rule","rules.filter.count.other":"{shown} of {count} rules","rules.column.on":"On","rules.column.rule":"Rule","rules.column.selects":"Applies to","rules.column.classes":"Types of access","rules.column.effect":"Effect","rules.column.except":"except {except}","rules.mark.added":"new","rules.mark.changed":"changed","rules.form.none":"Choose a rule in the table, or add a new one.","rules.form.malformed":"This rule cannot be edited in the form: {fields} do not have the shape of a rule. Edit it as text; the check says what is wrong.","rules.form.unreadable":"The form cannot read the rules ({error}); edit them as text.","rules.form.new_name":"New rule","rules.form.name":"Name","rules.form.id":"Id:","rules.form.enabled":"Switched on","rules.form.whom":"For","rules.form.whom.every":"Every local application","rules.form.whom.profile":"Profiles","rules.form.whom.client":"Applications","rules.form.whom.remote_grant":"(also its remote grant)","rules.form.subject":"Applies to (every kind of condition given must apply; one value of a kind is enough)","rules.form.except":"Except (every kind of condition given must apply; one value of a kind is enough)","rules.form.only_all":"Covers only what meets all of these at once: {kinds}. To cover what meets any one of them, make a rule for each.","rules.form.except_only_all":"Leaves out only what meets all of these at once: {kinds}.","rules.and":"and","rules.form.all":"everything","rules.form.add_condition":"+ Condition","rules.form.add_exception":"+ Exception","rules.form.classes":"Types of access","rules.form.remote_closed":"The profile remote is never given a change of configuration, a system action or a read of files: for those types of access this rule decides nothing.","rules.form.effect":"Effect","rules.form.effect_refused":"* A chosen type of access does not take this effect; the check will refuse the changes.","rules.form.whole_refused":'* A chosen type of access is a system action: it has no subject to select. The rule must apply to "everything" with no exception, or the check will refuse the changes.',"rules.form.remove_rule":"Delete rule","rules.form.remove_confirm":'Press again to delete – takes effect after "Apply"',"rules.form.search":"Search by name or id; Enter takes an id as typed","rules.form.more.one":"{count} more matches; type more to narrow the list.","rules.form.more.other":"{count} more match; type more to narrow the list.","rules.form.count.one":"{count} entity","rules.form.count.other":"{count} entities","rules.form.series.one":"{count} statistic","rules.form.series.other":"{count} statistics","rules.form.unknown":"unknown to Home Assistant","rules.form.remove":"Remove {id}","rules.form.list.entities":"Entities","rules.form.list.domains":"Domains","rules.form.list.devices":"Devices","rules.form.list.areas":"Areas","rules.form.list.floors":"Floors","rules.form.list.labels":"Labels","rules.form.list.device_classes":"Device classes","rules.form.list.integrations":"Integrations","rules.form.list.entity_categories":"Entity categories","rules.form.list.statistics":"External statistics","in_force.no_client":"No application is approved yet, so no rules apply to one.","in_force.label.domain":"Domain","in_force.loading":"Loading …","in_force.label.list_tools":"List tools","in_force.no_entity":"No entity matches.","in_force.label.in_registry":"In registry","in_force.yes":"yes","in_force.no":"no","in_force.label.devices":"Devices","in_force.label.floor":"Floor","in_force.label.labels":"Labels","in_force.label.device_class":"Device class","in_force.label.integration":"Integration","in_force.label.entity_category":"Entity category","in_force.no_rule":"No rule matches.","what_if.no_client":"No application is approved yet, so no call can be tested.","what_if.intro":"What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now. Nothing runs, nothing is asked for and nothing is recorded.","what_if.label.arguments":"Arguments (JSON)","what_if.button.foresee":"Test","what_if.not_json":"The arguments are not JSON.","what_if.asking":"Asking …","what_if.outcome.refused":"Refused before it runs.","what_if.outcome.filtered":"Runs; the filter then decides each item, so the rules above say only that the list runs.","what_if.outcome.approval":"Waits for your approval on this page.","what_if.outcome.runs":"Runs.","what_if.label.kill_switch":"Halted","what_if.halted":"Yes: the call is refused for that alone. Below is what it meets once tool calls run again.","what_if.label.decision":"Decision","what_if.label.outcome":"Outcome","what_if.label.record":"Record","what_if.label.changes":"Changes","common.error.detail":"{message} Cause: {detail}","error.request.too_large":"The request is too large.","error.request.shape":"The page sent an incomplete request. Reload it.","error.request.not_json":"The request must be JSON.","error.request.not_administrator":"Only a Home Assistant administrator can manage ha-airlock.","error.request.page_out_of_date":"The page is out of date. Open ha-airlock again.","error.answer_not_encoded":"The answer could not be encoded.","error.home_assistant_unread":"Home Assistant could not be read.","error.audit.record_number":"That is not a record number.","error.audit.unread":"The audit log could not be read.","error.audit.remove_unnamed":"The page sent an incomplete request. Reload it.","error.audit.not_removable":"No closed file of the audit log ends with that record. Reload the page.","error.audit.backup":"Nothing was removed: a backup is under way. Try again when it has ended; if none is, restart the App.","error.audit.removal_pending":"Nothing was removed: a removal of more files is on record and not ended. Remove up to that record or further, or restart the App when no backup is under way.","error.audit.not_removed":"The files were not removed, or not all of them. Check the App's log; if the audit log has a record of the removal, the next start with no backup under way ends it.","error.audit.failed":"The audit log takes no more records after a failed write, so ha-airlock refuses every write until it is restarted. Restart ha-airlock; the cause that follows says what became of this one.","error.audit.announcements":"The list does not know that choice for the announced records.","error.page.limit":"That is not a number of entries per page.","error.changes.unnamed":"The page sent an incomplete request. Reload it.","error.changes.cursor":"That change does not exist (any more).","error.list.cursor":"The list no longer holds the item this page started after.","error.changes.unknown":"That change does not exist (any more).","error.changes.undone":"Not undone: the change was undone already.","error.changes.not_made":"Not undone: the change was not made; there is nothing to undo.","error.changes.not_undoable":"Not undone: this change cannot be undone by this server.","error.changes.changed_since":"Not undone: the object has changed since.","error.changes.rule_label":"Not undone: the object is a label the owner's rules name, which ha-airlock does not change.","error.changes.unchecked":"Not undone: the object could not be read from Home Assistant.","error.changes.in_use":"Not undone: the object is still in use.","error.changes.gone":"Not undone: Home Assistant does not find the object any more.","error.changes.expired":"Not undone: Home Assistant no longer keeps what belonged to the deleted object.","error.changes.rules_unread":"Not undone: the owner's rules cannot be read, so no label is changed back.","error.changes.failed":"The undo reported a problem.","error.changes.forgotten":"Not undone: the object was forgotten.","error.changes.busy":"Nothing done: another undo or forget is still running. Try again shortly.","error.changes.not_announced":"Not undone: the undo could not be recorded in the audit log first, so nothing was changed.","error.forget.forgotten":"Not forgotten: the object was forgotten already.","error.forget.undone":"Not forgotten: the change was undone.","error.forget.not_forgettable":"Not forgotten: only the newest change of a scene, script or automation that stands can be forgotten.","error.forget.not_gone":"Not forgotten: Home Assistant still holds the object.","error.forget.unchecked":"Not forgotten: the object could not be read from Home Assistant.","error.forget.writing":"Not forgotten: a write of the object is still running.","error.forget.failed":"Forgetting reported a problem.","error.forget.not_announced":"Not forgotten: forgetting the object could not be recorded in the audit log first, so nothing was changed.","error.opened.unnamed":"The page sent an incomplete request. Reload it.","error.opened.not_as_shown":"Nothing acknowledged: an entity changed again, or is no longer waiting. Look at the list again.","error.opened.unrecorded":"Nothing acknowledged: it could not be recorded or stored. Check the App's log.","error.decision_unrecorded":"The decision could not be recorded and did not take effect.","error.approvals.unnamed":"The page sent an incomplete request. Reload it.","error.approvals.gone":"That call has expired or was already decided.","error.clients.unnamed":"The page sent an incomplete request. Reload it.","error.clients.profile":"Choose the profile the application is approved with.","error.clients.gone":"That request has expired or was already decided.","error.clients.grant_unnamed":"The page sent an incomplete request. Reload it.","error.clients.grant_gone":"That application is not approved any more.","error.clients.revoke_unsaved":"Access ended now, but that could not be recorded or saved. If ha-airlock restarts before it can write again, the application may get its access back: check the App's log, and look at this list after a restart.","error.in_force.client_unnamed":"The page sent an incomplete request. Reload it.","error.in_force.client_unknown":"No approved application has that id.","error.in_force.client_profiles":"The application holds grants of different profiles; choose one of them.","error.in_force.entity_shape":"That is not an entity id.","error.in_force.entity_unknown":"Home Assistant does not know that entity.","error.names.kind":"The page sent an incomplete request. Reload it.","error.in_force.class":"The page sent an incomplete request. Reload it.","error.in_force.group":"The page sent an incomplete request. Reload it.","error.rules.not_in_force":"ha-airlock refuses every call: its rules are not the ones last recorded.","error.rules.too_long":"The rules are longer than {limit} bytes.","error.rules.stale_draft":"Nothing changed: the rules changed since they were shown. Check your changes again.","error.rules.stale":"Nothing changed: the rules changed since they were shown. Look at them again.","error.rules.invalid":"Nothing changed: the rules are not valid.","error.rules.not_checked":"Nothing changed: the changes were not checked against the rules in force. Check them again.","error.rules.loosen":"Nothing changed: the changes loosen the rules. Check them and look at what they open first.","error.rules.shown_unnamed":"The page sent an incomplete request. Reload it.","error.rules.in_order":"Nothing changed: the stored rules are in order.","error.rules.broken":"Nothing changed: the stored rules are not the ones last recorded.","error.rules.failed":"The rules reported a problem.","error.restore.unnamed":"The page sent an incomplete request. Reload it.","error.restore.not_pending":"That restore was already acknowledged, or another came after it. Reload the page.","error.restore.unrecorded":"Not acknowledged: it could not be recorded. Check the App's log.","app.restored.text":"ha-airlock's data came from a backup ({time}). The access of every application was ended: approve again those you still use. The rules, the audit log and whether tool calls are halted are the backup's; check the rules. This also shows once after an update from a version before 0.112.0.","app.restored.log_begun":"ha-airlock's audit log was moved aside or removed, and a new one was begun ({time}). Which applications had been revoked was known only to the old log, so the access of every application was ended: approve again those you still use. Every tool call is refused until you accept or reset the rules, and the recorded history of entities from before this time is no longer given out.","app.restored.acknowledge":"I have checked it","error.halt.unnamed":"The page sent an incomplete request. Reload it.","error.halt.engaged_unrecorded":"Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.","error.halt.release_unrecorded":"Still halted: the release could not be recorded or stored. Check the App's log, then release again.","error.halt.press_unrecorded":"Not halted, but the press could not be recorded or stored. Check the App's log.","error.preferences.language_unknown":"Choose English, German or the browser's language.","error.preferences.none":"The page sent an incomplete request. Reload it.","error.preferences.appearance_unknown":"Choose light, dark or the browser's setting.","error.preferences.unstored":"The choice could not be stored. Check the App's log.","error.filters.view":"The page sent an incomplete request. Reload it.","error.filters.name":"A saved filter needs a name of at most 64 characters.","error.filters.query":"The filter is too long, or not a list's query.","error.filters.too_many":"A list keeps at most 20 saved filters. Remove one first.","error.filters.unknown":"There is no saved filter of that name.","error.session.unnamed":"The page sent an incomplete request. Reload it.","error.session.invalid":"No work session was opened: tick what it covers, and stay within the numbers offered.","error.session.open":"No work session was opened: one is open already.","error.session.unreviewed":"No work session was opened: look at what the last one changed and acknowledge it first.","error.session.halted":"No work session is open: ha-airlock is halted. Release it first.","error.session.rules":"No work session is open: the rules are not in order, or were changed just now.","error.session.client":"No work session is open: the application is not approved with the profile local.","error.session.unrecorded":"No work session was opened: it could not be recorded. Check the App's log.","error.session.gone":"That work session has ended already.","error.session.end_unrecorded":"The work session has ended, but that could not be recorded. Check the App's log.","error.session.not_pending":"That work session does not wait to be acknowledged. Reload the page.","error.session.review_unrecorded":"Not acknowledged: it could not be recorded. Check the App's log.","error.what_if.shape":"The page sent an incomplete request. Reload it.","error.what_if.tool_unnamed":"The page sent an incomplete request. Reload it.","error.what_if.arguments_not_object":"The arguments must be a JSON object.","notice.not_confined":"ha-airlock runs without its AppArmor profile in force (the kernel says: {label}). The profile is what keeps the server, should it be taken over, from writing outside its data folder and from executing programs. Check that AppArmor is enabled on the host and that the App's protection mode is on.","notice.policy_file":"The policy file {path} is no longer read: the rules on this page decide what an application may do. Remove the file once your rules are set.","notice.audit_size":"The audit log takes {mib} MiB. Nothing removes old records by itself: remove the oldest files under Activity, Audit log, once you no longer need them.","notice.disk_free":"Only {mib} MiB are free on the disk that holds the App's data. If it fills up, the audit log takes no more records and every call is refused. Free some space, or remove the audit log's oldest files under Activity, Audit log.","stop.unauthenticated":"the caller is not authenticated","stop.halted":"ha-airlock is halted","stop.rate_limited":"the application sent too many calls","stop.rules_broken":"the rules are not the ones last recorded","stop.unknown_tool":"there is no such tool","stop.undeclared_change":"the tool does not declare what it changes","stop.restored_entry":"Home Assistant gave the creation what it kept of a deleted object, or it could not be read back","stop.undeclared_action":"the tool does not declare what it does","stop.remote_profile":"open only to an application approved with the profile local","stop.undeclared_endpoint":"the tool tried to send Home Assistant a request it does not declare","stop.undeclared_subjects":"the tool does not declare what it is about","stop.own_app_unknown":"the App's own entities cannot be told apart","stop.own_app":"the entity belongs to ha-airlock's own App","stop.forwards":"the entity acts on other entities when it is controlled","stop.hassio_entity":"the entity belongs to the hassio integration, which starts and stops Apps","stop.lineage_unknown":"no record of removed entities is kept, so a removed entity's history cannot be told apart from this one's","stop.unregistered":"the entity has no entry in Home Assistant's entity registry, so what it acts on cannot be read","stop.invalid_arguments":"the arguments are not valid","stop.unresolved":"the subjects could not be read","stop.shape_mismatch":"the result does not have the declared shape","stop.filtered":"the rules left items of the list out","stop.too_large":"the change is too large to put before the owner","stop.rule_label":"the change touches a label the owner's rules name, or a label or an area they name does not exist in Home Assistant or could not be checked","stop.content_unchecked":"ha-airlock cannot read what this configuration would do","stop.never_service":"it calls a service ha-airlock never calls, whatever the rules say","stop.content_refused":"the configuration holds something ha-airlock does not write","stop.presence":"the entity tells where someone is: open only to an application approved with the profile local","stop.secret_state":"the entity is a text in password mode, or not known to be in text mode: its state, a password, is read by no application","stop.lock_minimum":"the configuration names a lock, an alarm panel, a garage, door or gate cover, a gas valve, a setting or a button of a device that holds one, or a text in password mode","stop.unsupported":"the entity does not state the feature the service needs, so Home Assistant would refuse it","stop.unknown_entity":"the configuration names an entity Home Assistant does not know","stop.undo":"an undo","stop.forget":"a forget","written.note":'Scenes, scripts, automations and dashboards ha-airlock wrote that still stand, each checked against the rules in force as writing it again would be. "No longer allowed" changes nothing in Home Assistant: what was written stays in effect until you undo or change it.',"written.empty":"ha-airlock wrote no scene, script or automation that still stands.","written.title":"{kind} {what}","written.title_named":'{kind} "{name}" ({what})',"written.state.allowed":"allowed by the rules in force","written.state.flagged":"no longer allowed: the rules in force would refuse it","written.state.undecided":"not decided","written.denied":"denied by {rules}","written.no_rule":"no rule allows it","written.at":"at {place}","written.object_unknown":"Its entity was never learned; its content was decided, the object itself was not.","written.changed_since":"Changed in Home Assistant since ha-airlock wrote it; an undo would be refused.","written.details":"As written and as it is now","written.column.written":"As written","written.column.now":"Now","written.load":"Check again","written.changed_since_fields":"Changed in Home Assistant since ha-airlock wrote it (fields: {fields}); an undo would be refused.","written.flagged_count":"{count} no longer allowed","opened.note":"Entities a change in Home Assistant (a new entity, a move into an area, a label) opened to an application under the rules in force; acknowledge each once you have looked at it.","opened.load":"Read again","opened.acknowledge":"Acknowledge","opened.acknowledge_all":"Acknowledge all shown","opened.done":"Acknowledged: {count}.","opened.new":"new","opened.rules":"rules: {rules}","opened.skipped.one":"{count} entity could not be compared: Home Assistant does not know its area or device.","opened.skipped.other":"{count} entities could not be compared: Home Assistant does not know their area or device.","opened.empty":"No change in Home Assistant opened anything.","opened.empty_since":"No change in Home Assistant opened anything since","opened.since":"since","opened.state.title":"Home Assistant's registries are not being watched","opened.state.starting":"Not yet read: what a change in Home Assistant opened is not known yet.","opened.state.behind":"The connection to Home Assistant is lost; a change may have gone unseen","opened.state.unreadable":"Home Assistant's registries cannot be read; a change may have gone unseen.","stop.client_unknown":"the application that wrote it is no longer approved","label.named":'"{name}"',"label.effect.allow":"Allow","label.effect.ask":"Ask first","label.effect.deny":"Deny","label.class.read":"Read","label.class.control":"Control","label.class.diagnose":"Diagnose","label.class.files":"Read configuration files","label.class.configure":"Change {kinds}","label.class.system:backup":"Start a backup","label.class.system:restart":"Restart Home Assistant Core","label.class.system:app":"Start, stop or restart an App","label.class.system:update":"Install an App's or Core's update","label.kind.helper":"Helper","label.kind.area":"Area","label.kind.label":"Label","label.kind.entity":"Entity","label.kind.scene":"Scene","label.kind.script":"Script","label.kind.automation":"Automation","label.kind.dashboard":"Dashboard","label.kinds.helper":"helpers","label.kinds.area":"areas","label.kinds.label":"labels","label.kinds.entity":"entities","label.kinds.scene":"scenes","label.kinds.script":"scripts","label.kinds.automation":"automations","label.kinds.dashboard":"dashboards","label.event.tool_call":"Tool call","label.event.client_approved":"Application approved","label.event.client_denied":"Application denied","label.event.action_approved":"Call approved","label.event.action_denied":"Call denied","label.event.action_expired":"Approval expired","label.event.action_withdrawn":"Approval withdrawn","label.event.kill_switch":"Halt","label.event.grant_issued":"Access issued","label.event.grant_revoked":"Access revoked","label.event.registry_opened":"Opened by a change in Home Assistant","label.event.registry_acknowledged":"Opening acknowledged","label.event.registry_baseline":"Registry baseline taken","label.event.rules":"Rules","label.event.segment_closed":"File of the audit log closed","label.event.segment_opened":"Next file of the audit log","label.event.carried":"Record carried over","label.event.segments_missing":"Files of the audit log missing","label.event.segments_removed":"Files of the audit log removed","label.event.change_undone":"Change undone","label.event.change_not_undone":"Change not undone","label.event.change_forgotten":"Object forgotten","label.event.change_not_forgotten":"Object not forgotten","label.event.change_undo_failed":"Undo failed","label.event.provisioning":"Creation of own user","label.event.outcome_unknown":"Outcome not known","label.event.data_restored":"Data restored, or audit log begun anew","label.announced.tool_call":"Tool call announced","label.announced.change_undone":"Undo announced","label.announced.change_forgotten":"Forgetting announced","label.announced.provisioning":"Creation of own user announced","label.announced_as":"Announced: {event}","label.decision.denied":"denied","label.decision.approved":"approved","label.decision.expired":"expired","label.decision.withdrawn":"withdrawn","label.decision.engaged":"halted","label.decision.released":"resumed","label.decision.filtered":"filtered","label.decision.undo":"undone","label.decision.forget":"forgotten","label.decision.bootstrap":"first start","label.decision.created":"created","label.decision.applied":"applied","label.decision.accepted":"accepted","label.decision.reset":"reset","label.decision.profile":"profile {profile}","preset.read-everything.name":"Read everything","preset.read-everything.description":"Every application of the profile local reads every entity and diagnoses the system. Denying the reading of an entity does not remove its name from the free text of a diagnosis.","preset.control-lights-and-switches.name":"Control lights and switches","preset.control-lights-and-switches.description":"Every application of the profile local switches every light and every switch, without asking.","preset.configure-helpers.name":"Configure helpers","preset.configure-helpers.description":"Every application of the profile local may propose a change to a helper; each one needs your approval.","session.title":"Work session","session.about":"In a work session one application does what you tick here without asking you each time. The rules still decide every call, everything is recorded, and afterwards you see what was done and can undo the changes.","session.choose":"Choose an application","session.no_client":"No application is approved with the profile local, so there is none to open a work session for.","session.scope.registries":"Helpers, areas, labels and names","session.scope.registries.about":"Create and change them; delete only what the work session created.","session.scope.dashboards":"Dashboards","session.scope.dashboards.about":"Create and change them; delete only what the work session created.","session.scope.acting":"Scenes, scripts and automations","session.scope.acting.about":"Create them; change and delete what the work session created. They go on working after it ends. Running them still waits for you.","session.scope.existing":"Existing scenes, scripts and automations too","session.scope.existing.about":"Change and delete those that were there before. An application that was misled can take the point out of an automation that protects your home, and you see it only in the review.","session.scope.backup":"One backup","session.scope.backup.about":"Create a backup with the settings stored in Home Assistant, once.","session.scope.control":"Switching what your rules ask about","session.scope.control.about":"Control an entity directly without asking you. It takes effect at once and cannot be undone.","session.scope.apps.one":"Start, stop and restart Apps: {count} chosen","session.scope.apps.other":"Start, stop and restart Apps: {count} chosen","session.scope.apps.about":"At most 10 times, only the Apps ticked here. It cannot be undone.","session.scope.apps_named":"Start and stop of {apps}","session.no_apps":"Home Assistant names no App.","session.still_asks":"These still wait for you: locks, alarm panels and the like; updates and a restart of Home Assistant; running scenes, scripts and automations; a script or an automation that sends a message or uses an entity your rules ask about; deleting any other thing that was there before; and any change that could alter what your rules decide.","session.label.minutes":"Minutes (at most {max})","session.label.writes":"Calls (at most {max})","session.label.scope":"Covers","session.label.opened":"Opened","session.label.until":"Ends at the latest","session.label.ended":"Ended","session.label.used":"Calls","session.label.refused":"Calls refused","session.used_of":"{used} of {writes}","session.idle.one":"or in {count} minute without another call","session.idle.other":"or in {count} minutes without another call","session.changes":"What it did so far, newest first:","session.no_changes":"Nothing was done.","session.label.automations":"New automations (at most {max})","session.label.existing":"Existing ones changed or deleted (at most {max})","session.used.automations":"{used} of {max} new automations","session.used.existing":"{used} of {max} existing ones","session.acts_unread":"What this work session did besides these changes could not be read. Look at the audit log before you acknowledge it.","session.made.acting":"What acts by itself: scenes, scripts and automations","session.made.quiet":"Everything else that was changed","session.made.acts":"What cannot be undone","session.act.done":"Done","session.act.open":"Not finished yet, or its outcome is not known","session.button.open":"Open work session","session.button.end":"End now","session.button.acknowledge":"I have looked at it","session.button.undo":"Undo everything","session.button.undo_confirm":"Yes, undo everything","session.button.busy":"Working …","session.undo_confirm":"Every change of this work session is undone, newest first. What was changed since then stays as it is, and so does what cannot be undone.","session.undone.one":"{count} change undone.","session.undone.other":"{count} changes undone.","session.undone_differs.one":"For {count} of them Home Assistant did not give everything back; the audit log says what.","session.undone_differs.other":"For {count} of them Home Assistant did not give everything back; the audit log says what.","session.undone_left.one":"{count} was not undone; undo it by itself to see why.","session.undone_left.other":"{count} were not undone; undo one by itself to see why.","session.acknowledged":"Done. You can open another work session.","session.review.about":"This work session has ended. Look at what it did; you can undo each change or all of them. Another one opens only after you have acknowledged this one.","session.bar.title":"A work session is open","session.bar":"{application}: {scope}. Minutes left: {minutes}, calls left: {writes}.","session.bar.not_current":"Not current; as last read:","session.bar.link":"Show","session.bar.review":"A work session has ended and waits for you to look at what it changed.","session.reason.time":"The time was up.","session.reason.idle":"Nothing was done for too long.","session.reason.clock":"The clock was set back.","session.reason.administrator":"An administrator ended it.","session.reason.denied":"An administrator denied a call of the application.","session.reason.refused":"Too many calls of the application were refused.","session.reason.kill_switch":"ha-airlock was halted.","session.reason.rules":"The rules were changed.","session.reason.revoked":"The access of the application was revoked.","session.reason.profile":"The application was given another profile.","session.reason.restart":"ha-airlock was restarted.","label.event.session_opened":"Work session opened","label.event.session_ended":"Work session ended","label.event.session_reviewed":"Work session acknowledged","audit.label.session":"Work session","changes.in_session":"in a work session","what_if.outcome.in_session":"Runs: the open work session covers it."};function $t(n,e){return e===void 0?n:n.replace(/\{(\w+)\}/g,(t,s)=>Object.hasOwn(e,s)?String(e[s]):t)}function xn(n,e,t,s,i){let l=new Intl.PluralRules(e).select(s),d=n[`${t}.${l}`]??n[`${t}.other`]??t;return $t(d,{count:s,...i})}var _t=(document.documentElement.lang||"").toLowerCase().split("-")[0]==="de"?"de":"en",An=_t==="de"?_n:yt;function j(n){return Object.hasOwn(yt,n)}function r(n,e){return $t(An[n],e)}function w(n,e,t){return xn(An,_t,n,e,t)}var rs=new Intl.DateTimeFormat(_t,{dateStyle:"medium",timeStyle:"medium"});function x(n){let e=new Date(n);return n===""||Number.isNaN(e.getTime())?n:rs.format(e)}function S(n){return n===""?"":n.replace("T"," ").replace(/(\.\d+)?Z$/,"")+" UTC"}var ss=document.querySelector('meta[name="airlock-token"]'),Sn=ss?.content??"";function xt(n){return j(n.key)?r(n.key,n.params):n.key}function Fe(n){let e=`stop.${n}`;return j(e)?r(e):n}function is(n){if(typeof n.key=="string"&&j(n.key)){let e=typeof n.params=="object"&&n.params!==null?n.params:void 0,t=r(n.key,e);return typeof n.detail=="string"&&n.detail!==""?r("common.error.detail",{message:t,detail:n.detail}):t}return typeof n.error=="string"&&n.error!==""?n.error:void 0}var _e=class extends Error{status;constructor(e,t){super(t),this.status=e}};function E(n){return Rn(n,{headers:{"X-Airlock-Token":Sn,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function T(n,e){return En(n,JSON.stringify(e))}function En(n,e){return Rn(n,{method:"POST",headers:{"X-Airlock-Token":Sn,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:e})}async function Rn(n,e){let t=await fetch(n,e);if(!t.ok){let s=r("common.error.status",{status:t.status});try{s=is(await t.json())??s}catch{}throw new _e(t.status,s)}return await t.json()}var Tn=()=>E("api/v1/status");function We(n,e){let t=e?.toString()??"";return t?`${n}?${t}`:n}var At=["read","control","configure:entity","configure:helper","configure:scene","configure:script","configure:automation"],X=()=>E("api/v1/clients");async function Ue(){let n=await X(),e=[];for(let t of n.clients??[])e.some(s=>s.id===t.id&&s.profile===t.profile)||e.push(t);return e.sort((t,s)=>t.id===s.id?t.profile.localeCompare(s.profile):t.id<s.id?-1:1),{clients:e}}var Ln=()=>E("api/v1/clients/waiting");function Cn(n,e,t){return T("api/v1/clients/decide",{code:n,approve:e,profile:t})}function zn(n){return T("api/v1/restore/acknowledge",{record:n})}function Pn(n){return T("api/v1/halt",{engage:n})}var Nn=()=>E("api/v1/session");function Dn(n,e,t){return T("api/v1/session/open",{client:n,scope:e,numbers:t})}var Hn=()=>E("api/v1/session/apps"),jn=n=>E(`api/v1/session/acts?${new URLSearchParams({session:n}).toString()}`);function xe(n,e){return T(`api/v1/session/${n}`,{session:e})}function On(n){return T("api/v1/session/undo",{session:n})}var qn=()=>E("api/v1/preferences");function St(n){return T("api/v1/preferences",n)}function Mn(n){return T("api/v1/clients/revoke",{grant:n})}var Fn=n=>E(We("api/v1/in-force",n));function Wn(n,e,t){let s=new URLSearchParams({entity:n,client:e,profile:t});return E(`api/v1/explain?${s.toString()}`)}var Un=()=>E("api/v1/tools");function In(n,e,t,s){let i=JSON.stringify({client:n,profile:e,tool:t});return En("api/v1/what-if",`${i.slice(0,-1)},"arguments":${s}}`)}function Bn(n){return T("api/v1/audit/remove",{through:n})}var Ae=n=>E(We("api/v1/audit",n)),Et=n=>E(We("api/v1/changes",n));function Ie(n){return T("api/v1/changes/undo",{id:n})}function Jn(n){return T("api/v1/changes/forget",{id:n})}var se=n=>E(We("api/v1/written",n)),Vn=()=>E("api/v1/opened");function Kn(n){return T("api/v1/opened/acknowledge",{items:n})}var Zn=()=>E("api/v1/filters");function Gn(n,e,t){return T("api/v1/filters",{view:n,name:e,query:t})}function Qn(n,e){return T("api/v1/filters/delete",{view:n,name:e})}var ie=()=>E("api/v1/approvals");function Yn(n,e){return T("api/v1/approvals/decide",{id:n,approve:e})}var ae=()=>E("api/v1/rules");function Xn(n,e){return T("api/v1/rules/check",{base:n,rules:e})}function er(n,e,t){return T("api/v1/rules",{base:n,rules:e,shown:t})}function tr(n){return T("api/v1/rules/accept",{shown:n})}function nr(){return T("api/v1/rules/reset",{})}var rr=()=>E("api/v1/presets");var W={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},oe=n=>(...e)=>({_$litDirective$:n,values:e}),I=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,s){this._$Ct=e,this._$AM=t,this._$Ci=s}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:as}=yn,sr=n=>n;var ar=n=>n.strings===void 0,ir=()=>document.createComment(""),le=(n,e,t)=>{let s=n._$AA.parentNode,i=e===void 0?n._$AB:e._$AA;if(t===void 0){let l=s.insertBefore(ir(),i),d=s.insertBefore(ir(),i);t=new as(l,d,n,n.options)}else{let l=t._$AB.nextSibling,d=t._$AM,c=d!==n;if(c){let h;t._$AQ?.(n),t._$AM=n,t._$AP!==void 0&&(h=n._$AU)!==d._$AU&&t._$AP(h)}if(l!==i||c){let h=t._$AA;for(;h!==l;){let m=sr(h).nextSibling;sr(s).insertBefore(h,i),h=m}}}return t},B=(n,e,t=n)=>(n._$AI(e,t),n),os={},de=(n,e=os)=>n._$AH=e,or=n=>n._$AH,Be=n=>{n._$AR(),n._$AA.remove()};var lr=(n,e,t)=>{let s=new Map;for(let i=e;i<=t;i++)s.set(n[i],i);return s},C=oe(class extends I{constructor(n){if(super(n),n.type!==W.CHILD)throw Error("repeat() can only be used in text expressions")}dt(n,e,t){let s;t===void 0?t=e:e!==void 0&&(s=e);let i=[],l=[],d=0;for(let c of n)i[d]=s?s(c,d):d,l[d]=t(c,d),d++;return{values:l,keys:i}}render(n,e,t){return this.dt(n,e,t).values}update(n,[e,t,s]){let i=or(n),{values:l,keys:d}=this.dt(e,t,s);if(!Array.isArray(i))return this.ut=d,l;let c=this.ut??=[],h=[],m,u,g=0,v=i.length-1,k=0,R=l.length-1;for(;g<=v&&k<=R;)if(i[g]===null)g++;else if(i[v]===null)v--;else if(c[g]===d[k])h[k]=B(i[g],l[k]),g++,k++;else if(c[v]===d[R])h[R]=B(i[v],l[R]),v--,R--;else if(c[g]===d[R])h[R]=B(i[g],l[R]),le(n,h[R+1],i[g]),g++,R--;else if(c[v]===d[k])h[k]=B(i[v],l[k]),le(n,i[g],i[v]),v--,k++;else if(m===void 0&&(m=lr(d,k,R),u=lr(c,g,v)),m.has(c[g]))if(m.has(c[v])){let q=u.get(d[k]),ct=q!==void 0?i[q]:null;if(ct===null){let nn=le(n,i[g]);B(nn,l[k]),h[k]=nn}else h[k]=B(ct,l[k]),le(n,i[g],ct),i[q]=null;k++}else Be(i[v]),v--;else Be(i[g]),g++;for(;k<=R;){let q=le(n,h[R+1]);B(q,l[k]),h[k++]=q}for(;g<=v;){let q=i[g++];q!==null&&Be(q)}return this.ut=d,de(n,h),N}});var ls={info:"M11,9H13V7H11M12,20C7.59,20 4,16.41 4,12C4,7.59 7.59,4 12,4C16.41,4 20,7.59 20,12C20,16.41 16.41,20 12,20M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M11,17H13V11H11V17Z",warning:"M12,2L1,21H23M12,6L19.53,19H4.47M11,10V14H13V10M11,16V18H13V16",error:"M11,15H13V17H11V15M11,7H13V13H11V7M12,2C6.47,2 2,6.5 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20Z",success:"M20,12A8,8 0 0,1 12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4C12.76,4 13.5,4.11 14.2,4.31L15.77,2.74C14.61,2.26 13.34,2 12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12M7.91,10.08L6.5,11.5L11,16L21,6L19.59,4.58L11,13.17L7.91,10.08Z"},dr=n=>a`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path fill="currentColor" d=${ls[n]}></path></svg>`;var $=f`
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
  /* A value as it is: its runs of spaces are seen, and it does not turn
     what stands beside it. */
  code {
    white-space: pre-wrap;
    unicode-bidi: isolate;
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
`;function p(n,e,t){return a`<div class="alert ${n}" role=${n==="error"||n==="warning"?"alert":"status"}>
    ${dr(n)}
    <div class="body">${t?a`<div class="title">${t}</div>`:o}${e}</div>
  </div>`}var Rt="airlock-moved";function Je(){window.dispatchEvent(new Event(Rt))}var A=class{constructor(e){this.host=e;e.addController(this)}host;timer;onMoved=()=>this.start();get on(){return this.timer!==void 0}start(){window.clearTimeout(this.timer),this.timer=window.setTimeout(()=>{this.timer=void 0,this.host.requestUpdate()},1e3),this.host.requestUpdate()}hostConnected(){window.addEventListener(Rt,this.onMoved)}hostDisconnected(){window.removeEventListener(Rt,this.onMoved),window.clearTimeout(this.timer),this.timer=void 0}};function Ve(n,e){return n!==void 0&&n.every((t,s)=>e[s]===t)}function O(n,e){let t=`${n}${e}`;return j(t)?r(t):void 0}function D(n){return O("label.effect.",n)??n}var cr="configure:";function H(n){if(n.startsWith(cr)){let e=n.slice(cr.length),t=O("label.kinds.",e);return t===void 0?n:r("label.class.configure",{kinds:t})}return O("label.class.",n)??n}function z(n){return O("label.kind.",n)??n}function Ke(n,e){return r(n==="control"&&e.startsWith("notify.")?"approvals.use.notify":`approvals.use.${n}`)}function y(n){return n===""?"":`⁨${n}⁩`}function _(n,e){let t=n.replace(/[^\x20-\x7e]/gu,encodeURIComponent);return e?`${y(e)} (${t})`:t}function pr(n){return r("label.named",{name:y(n)})}function Se(n){let e=["registries","dashboards","acting","existing","backup","control"].filter(t=>n[t]).map(t=>r(`session.scope.${t}`));return n.apps?.length&&e.push(r("session.scope.apps_named",{apps:n.apps.join(", ")})),e.join("; ")}function Ee(n){return _(n.client,n.client_name)}function gr(n){return O("session.reason.",n)??n}function Re(n){return O("label.event.",n)??n}var ur="outcome_unknown";function Ze(n){return n.phase==="intent"?O("label.announced.",n.event)??r("label.announced_as",{event:n.event}):Re(n.event)}function Ge(n){return n.phase==="intent"?n.pair===void 0?"open":n.pair.event===ur?"unknown":"announced":n.event===ur?"unknown":n.intent===void 0?"alone":"outcome"}var hr="profile ";function ce(n){return n.startsWith(hr)?r("label.decision.profile",{profile:n.slice(hr.length)}):O("label.effect.",n)??O("label.decision.",n)??O("stop.",n)??n}function fr(n){let e=Object.entries(n.omitted_by??{}).sort(([s],[i])=>s.localeCompare(i));return e.length===0?"":` (${e.map(([s,i])=>{let l=`audit.omitted_by.${s}`;return j(l)?r(l,{count:i}):`${i} ${s}`}).join(", ")})`}var Tt=f`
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
`;function Te(n){return a`<span class="chip dense effect ${n==="allow"||n==="ask"||n==="deny"?n:""}">${D(n)}</span>`}var Qe=f`
  ${Tt}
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
`;function ue(n){let e=n.rules??[];return a`${n.effect?Te(n.effect):o}${n.no_match?a`<span class="marker">${r("cell.no_rule")}</span>`:o}${n.raised?a`<span class="marker">${r("cell.raised")}</span>`:o}${n.by_content?a`<span class="marker">${r("cell.by_content")}</span>`:o}
    ${n.stop?a`<span class="rules">${r("cell.stop",{stop:Fe(n.stop)})}</span>`:e.length>0?a`<span class="rules">${e.join(", ")}</span>`:o}`}function P(n){return/[^\x00-\x7f]/.test(n)?n.split(/("(?:[^"\\]|\\.)*"?)/s).map((e,t)=>t%2===1?a`<bdi>${e}</bdi>`:e):n}var Ye=f`
  .confirm {
    color: var(--error-color);
    margin: var(--ha-space-2) 0;
  }
`;function Xe(n){if(n.confirm!==n.id)return a`<button ?disabled=${n.busy!==""||n.held} @click=${n.press}>
      ${n.busy===n.id?r("changes.button.undoing"):r("changes.button.undo")}
    </button>`;let e=n.creation?r("changes.undo.deletes",{what:n.what}):n.empties?r("changes.undo.empties",{what:n.what}):r("changes.undo.restores",{what:n.what});return a`<p class="confirm" role="alert">${e}</p>
    <button class="danger" ?disabled=${n.busy!==""||n.held} @click=${n.press}>${r("changes.button.undo_confirm")}</button>
    <button class="plain" @click=${n.cancel}>${r("common.cancel")}</button>`}function et(n,e,t){return t?`${z(n)} ${pr(t)}${e?` (${y(e)})`:""}`:e?`${z(n)} ${y(e)}`:z(n)}function mr(n){let e=y(n.object??""),t=y(n.name_before??""),s=y(n.name_after??""),i=z(n.kind),l=`${i}${e?` ${e}`:""}`;if(n.creation)return e&&s?r("changes.title.created_named",{kind:i,name:s,object:e}):r("changes.title.created",{what:l});if(n.deletion)return e&&t?r("changes.title.deleted_named",{kind:i,name:t,object:e}):r("changes.title.deleted",{what:l});if(e&&t&&s&&t!==s)return r("changes.title.renamed",{kind:i,before:t,after:s,object:e});let d=s||t;return e&&d?r("changes.title.changed_named",{kind:i,name:d,object:e}):r("changes.title.changed",{what:l})}function tt(n){return n.differs?.length?r("changes.done_differs",{fields:n.differs.map(y).join(", ")}):r("changes.done")}function nt(n){let e=n.attached??[],t=n.referrers??[],s=a`<ul class="note">
    ${t.map(i=>a`<li><code>${i}</code></li>`)}
  </ul>`;return n.deletion?a`${e.length?a`<p class="note">${r("changes.kept.title")}</p>
          <div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${r("common.column.field")}</th>
                  <th>${r("changes.kept.column.value")}</th>
                </tr>
              </thead>
              <tbody>
                ${e.map(i=>a`<tr><td><bdi>${i.field}</bdi></td><td><code>${P(i.value)}</code></td></tr>`)}
              </tbody>
            </table>
          </div>`:a`<p class="note">${r("changes.kept.unrecorded")}</p>`}
    <p class="note">${r("changes.referrers.title")}</p>
    ${t.length?s:a`<p class="note">${r("changes.referrers.none")}</p>`}`:t.length?a`<p class="note">${r("changes.referrers.title")}</p>${s}`:o}var ds=1e4;function cs(n){return n<60?r("common.age.seconds",{s:n}):r("common.age.minutes",{m:Math.floor(n/60),s:n%60})}function us(n){return n.change?n.change.creation?r("approvals.verb.creates"):r(n.change.deletion?"approvals.verb.deletes":"approvals.verb.changes"):""}var Lt=class extends b{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;hold=new A(this);constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=[$,f`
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
  `];connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},ds)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await ie();if(e!==this.request)return;let s=i=>i.map(l=>l.id);(this.error!==""||!Ve(this.waiting&&s(this.waiting),s(t.approvals)))&&this.hold.start(),this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error===""&&this.hold.start(),this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(!(this.busy!==""||this.hold.on)){this.busy=e;try{await Yn(e,t),this.message=t?r("approvals.done.approved"):r("approvals.done.denied"),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{await this.load(),this.busy="",this.hold.start()}}}render(){return a`
      ${this.error?p("error",this.error):o}
      ${this.failure?p("error",this.failure):o}
      ${this.message?p("success",this.message):o}
      ${this.waiting?this.renderList(this.waiting):o}
    `}renderList(e){return e.length===0?a`<p>${r("approvals.empty")}</p>`:C(e,t=>t.id,t=>this.renderCall(t))}renderSwatch(e){return a`<svg class="swatch" viewBox="0 0 16 16" role="img" aria-label=${r("approvals.swatch",{colour:e})}>
      <rect x="0.5" y="0.5" width="15" height="15" rx="3" fill=${e}></rect>
    </svg>`}renderCall(e){let t=e.change,s=this.busy!==""||this.hold.on;return a`<section>
      <p><strong><bdi>${e.summary}</bdi></strong>${e.colour?this.renderSwatch(e.colour):o}</p>
      <dl>
        ${e.entities.map(i=>a`<dt>${i.kind==="app"?r("common.label.app"):r("common.label.entity")}</dt>
              <dd>${i.id}${i.name?` — ${y(i.name)}`:""}</dd>
              ${i.kind==="app"?o:a`<dt>${r("approvals.label.state_now")}</dt>
                    <dd>${i.known?y(i.state):r("approvals.state_unknown")}</dd>`}
              ${i.rules?.length?a`<dt>${r("approvals.label.decided_by")}</dt>
                    <dd>
                      ${i.use?`${Ke(i.use,i.id)}: `:""}${i.rules.join(", ")}
                    </dd>`:o}
              ${i.unlisted?a`<dt>${r("approvals.label.source")}</dt>
                    <dd>${r("approvals.source_unlisted")}</dd>`:o}`)}
        ${t?a`<dt>${us(e)}</dt>
              <dd>${z(t.kind)}${t.object?` ${y(t.object)}`:""}${t.name?` — ${y(t.name)}`:""}</dd>`:o}
        <dt>${r("approvals.label.requested_by")}</dt>
        <dd>${_(e.client,e.client_name)}</dd>
        <dt>${r("common.label.tool")}</dt>
        <dd><bdi>${e.tool}</bdi></dd>
        <dt>${r("approvals.label.arguments")}</dt>
        <dd><code>${P(e.arguments)}</code></dd>
        <dt>${r("common.label.waiting_since")}</dt>
        <dd>${cs(e.waiting_seconds)}</dd>
      </dl>
      ${t?a`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${r("common.column.field")}</th>
                    <th>${t.creation?"—":r("approvals.column.now")}</th>
                    <th>${t.deletion?"—":r("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(i=>this.renderRow(i))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${r(t.creation?"approvals.note.creation":t.deletion?"approvals.note.deletion":"approvals.note.update")}
              ${t.note??""}
            </p>
            ${nt(t)}`:o}
      ${e.system?p("warning",r("approvals.note.system"),r("approvals.title.system")):o}
      <p class="note">${r("approvals.note.summary")}</p>
      <button class="accent" ?disabled=${s} @click=${()=>{this.decide(e.id,!0)}}>
        ${this.busy===e.id?r("common.sending"):r("common.approve")}
      </button>
      <button ?disabled=${s} @click=${()=>{this.decide(e.id,!1)}}>${r("common.deny")}</button>
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td><bdi>${e.field}</bdi></td>
      <td>${e.in_before?a`<code>${P(e.before)}</code>`:o}</td>
      <td>${e.in_after?a`<code>${P(e.after)}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-approvals",Lt);function br(n,e,t,s=(i,l)=>l){let i=[];for(let[l,d]of n){let c=e.find(h=>h.name===l);for(let h of d){let m;c!==void 0?m=`${c.label}: ${s(l,h)}`:m=t.find(u=>u.name===l&&u.value===h)?.label??`${l}: ${h}`,i.push({name:l,value:h,label:m})}}return i}var Ct=[25,50,200],rt=Ct[0],hs=300,ps=new Set(["q","limit","after"]);function he(){let n=location.hash.replace(/^#\/?/,""),e=n.indexOf("?");return e<0?[n,""]:[n.slice(0,e),n.slice(e+1)]}var J=f`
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
`,zt=class extends b{static properties={view:{},route:{},layout:{},facets:{attribute:!1},choices:{attribute:!1},fetch:{attribute:!1},extra:{attribute:!1},renderItem:{attribute:!1},renderDetail:{attribute:!1},key:{attribute:!1},groupOf:{attribute:!1},facetLabel:{attribute:!1},countLabel:{attribute:!1},onExpand:{attribute:!1},empty:{},answer:{state:!0},error:{state:!0},loading:{state:!0},q:{state:!0},selected:{state:!0},limit:{state:!0},cursors:{state:!0},open:{state:!0},saved:{state:!0},savedError:{state:!0},naming:{state:!0}};request=0;started=!1;extraText="";hold=new A(this);searchTimer;onHash=()=>this.adoptHash();constructor(){super(),this.view="audit",this.route="",this.layout="chips",this.facets=[],this.choices=[],this.fetch=void 0,this.extra=void 0,this.renderItem=()=>o,this.renderDetail=void 0,this.key=e=>String(e),this.groupOf=void 0,this.facetLabel=void 0,this.countLabel=void 0,this.emptyLabel=void 0,this.onExpand=void 0,this.empty="",this.answer=void 0,this.error="",this.loading=!1,this.q="",this.selected=new Map,this.limit=rt,this.cursors=[""],this.open=new Set,this.saved=[],this.savedError="",this.naming=!1}createRenderRoot(){return this}connectedCallback(){super.connectedCallback(),window.addEventListener("hashchange",this.onHash)}disconnectedCallback(){super.disconnectedCallback(),window.removeEventListener("hashchange",this.onHash),window.clearTimeout(this.searchTimer)}willUpdate(e){if(!e.has("extra"))return;let t=this.extra?.toString()??"";t!==this.extraText&&(this.extraText=t,this.started&&this.first())}updated(){if(this.started||this.fetch===void 0)return;this.started=!0;let[e,t]=he();e===this.route&&this.setQuery(t),this.loadSaved(),this.load()}reload(){this.load()}adoptHash(){let[e,t]=he();if(!(e!==this.route||t===this.queryText())){if(t===""){this.writeHash();return}this.setQuery(t),this.first()}}setQuery(e){let t=new URLSearchParams(e),s=new Map;for(let[l,d]of t){if(ps.has(l)||d==="")continue;let c=s.get(l)??[];c.includes(d)||c.push(d),s.set(l,c)}this.selected=s,this.q=t.get("q")??"";let i=Number(t.get("limit")??rt);this.limit=Ct.includes(i)?i:rt}query(){let e=new URLSearchParams;this.q.trim()!==""&&e.set("q",this.q.trim());for(let[t,s]of this.selected)for(let i of s)e.append(t,i);return this.limit!==rt&&e.set("limit",String(this.limit)),e}queryText(){return this.query().toString()}writeHash(){let[e]=he();if(e!==this.route)return;let t=this.queryText();history.replaceState(null,"",`#/${this.route}${t?`?${t}`:""}`)}filtered(){return this.q.trim()!==""||this.selected.size>0}first(){this.cursors=[""],this.open=new Set,this.writeHash(),this.load()}async load(){let e=this.fetch;if(e===void 0)return;let t=++this.request,s=this.query();s.set("limit",String(this.limit));for(let[l,d]of this.extra??[])s.append(l,d);let i=this.cursors[this.cursors.length-1]??"";i!==""&&s.set("after",i),this.loading=!0;try{let l=await e(s);if(t!==this.request)return;this.answer=l,this.error="",this.dispatchEvent(new CustomEvent("airlock-list-answer",{detail:l}))}catch(l){t===this.request&&(this.answer=void 0,this.error=l instanceof Error?l.message:String(l),this.dispatchEvent(new CustomEvent("airlock-list-error")),i!==""&&(this.cursors=[""],this.load()))}finally{t===this.request&&(this.loading=!1)}}async loadSaved(){try{this.saved=(await Zn()).filters[this.view]??[],this.savedError=""}catch(e){this.savedError=e instanceof Error?e.message:String(e)}}onSearch(e){this.q=e.target.value,this.cursors=[""],window.clearTimeout(this.searchTimer),this.searchTimer=window.setTimeout(()=>this.first(),hs)}toggle(e,t){let s=new Map(this.selected),i=s.get(e)??[],l=i.includes(t)?i.filter(d=>d!==t):[...i,t];l.length>0?s.set(e,l):s.delete(e),this.selected=s,this.first()}clear(){window.clearTimeout(this.searchTimer),this.q="",this.selected=new Map,this.first()}onLimit(e){this.limit=Number(e.target.value),this.first()}older(){let e=this.answer?.next??"";e!==""&&(this.cursors=[...this.cursors,e],this.open=new Set,this.load())}newer(){this.cursors.length<=1||(this.cursors=this.cursors.slice(0,-1),this.open=new Set,this.load())}applySaved(e){this.setQuery(e.query),this.first()}async save(e){e.preventDefault();let t=new FormData(e.target),s=String(t.get("name")??"").trim();if(s!=="")try{this.saved=(await Gn(this.view,s,this.queryText())).filters[this.view]??[],this.savedError="",this.naming=!1}catch(i){this.savedError=i instanceof Error?i.message:String(i)}}async removeSaved(e){if(!this.hold.on){this.hold.start();try{this.saved=(await Qn(this.view,e.name)).filters[this.view]??[],this.hold.start(),this.savedError=""}catch(t){this.savedError=t instanceof Error?t.message:String(t)}}}toggleRow(e){let t=this.key(e),s=new Set(this.open);s.has(t)?s.delete(t):(s.add(t),this.onExpand?.(e)),this.open=s}label(e,t){return this.facetLabel?.(e,t)||t.name||t.value||r("list.value.none")}values(e){let s=[...this.answer?.facets?.[e]??[]];for(let i of this.selected.get(e)??[])s.some(l=>l.value===i)||s.push({value:i,count:0});return s}render(){let e=this.layout==="columns"?o:this.facets.map(s=>this.renderFacetChip(s)),t=a`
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
      ${this.error?a`<div class="list-error">${p("error",this.error)}</div>`:o}
      ${this.answer?this.renderAnswer(this.answer):this.loading?a`<p class="list-note">${r("list.loading")}</p>`:o}
    `;return this.layout!=="columns"?t:a`<div class="list-columns">
      <aside>${this.facets.map(s=>this.renderFacetColumn(s))}</aside>
      <div>${t}</div>
    </div>`}renderValue(e,t){let s=(this.selected.get(e)??[]).includes(t.value);return a`<label class="facet-value">
      <input type="checkbox" .checked=${s} @change=${()=>this.toggle(e,t.value)} />
      <span class="name"><bdi>${this.label(e,t)}</bdi></span>
      <span class="count">${t.count}</span>
    </label>`}renderFacetChip(e){let t=this.values(e.name),s=(this.selected.get(e.name)??[]).length;return a`<details class="facet ${s>0?"active":""}">
      <summary class="chip">${e.label}${s>0?` (${s})`:""} ▾</summary>
      <div class="facet-panel">
        ${t.length===0?a`<span class="list-note">${r("list.facet.none")}</span>`:t.map(i=>this.renderValue(e.name,i))}
        ${this.renderCut(e.name)}
      </div>
    </details>`}renderCut(e){let t=this.answer?.facets_cut?.[e]??0;return t>0?a`<span class="list-note">${w("list.facet.cut",t)}</span>`:o}renderFacetColumn(e){let t=this.values(e.name);return a`<h4>${e.label}</h4>
      <div class="facet-values">
        ${t.length===0?a`<span class="list-note">${r("list.facet.none")}</span>`:t.map(s=>this.renderValue(e.name,s))}
        ${this.renderCut(e.name)}
      </div>`}renderSelection(){if(!this.filtered())return o;let e=(s,i)=>this.label(s,this.values(s).find(l=>l.value===i)??{value:i,count:0}),t=br(this.selected,this.facets,this.choices,e).map(s=>a`<span class="chip chip-filter"
          >${s.label}<button
            type="button"
            class="remove"
            aria-label=${r("list.filter.remove")}
            @click=${()=>this.toggle(s.name,s.value)}
          >
            ×
          </button></span
        >`);return a`<div class="chips">
      ${t}
      <button type="button" class="plain s" @click=${this.clear}>${r("list.filter.clear")}</button>
    </div>`}renderSaved(){return a`<div class="saved">
      ${this.saved.length>0?a`<span class="list-note">${r("list.saved.label")}</span>`:o}
      ${C(this.saved,e=>e.name,e=>a`<span class="chip chip-filter"
            ><button type="button" class="name" title=${e.query} @click=${()=>this.applySaved(e)}>${e.name}</button
            ><button type="button" class="remove" aria-label=${r("list.saved.delete",{name:e.name})} ?disabled=${this.hold.on} @click=${()=>{this.removeSaved(e)}}>
              ×
            </button></span
          >`)}
      ${this.naming?a`<form @submit=${this.save}>
            <input name="name" maxlength="64" required placeholder=${r("list.saved.name")} aria-label=${r("list.saved.name")} />
            <button type="submit" class="s">${r("list.saved.store")}</button>
            <button type="button" class="plain s" @click=${()=>this.naming=!1}>${r("common.cancel")}</button>
          </form>`:this.filtered()?a`<button type="button" class="s" @click=${()=>this.naming=!0}>${r("list.saved.save")}</button>`:o}
    </div>
    ${this.savedError?a`<div class="list-error">${p("error",this.savedError)}</div>`:o}`}renderAnswer(e){let t=e.items??[],s=this.renderPager(e,t.length);if(t.length===0){let i=(e.next??"")!=="",l=this.emptyLabel?.(e)??(i?r("list.empty_more"):this.cursors.length>1?r("list.empty_older"):this.filtered()?r("list.empty_filtered"):this.empty);return a`${i||this.cursors.length>1?s:o}
        <p>${l}</p>`}return a`${s}
      <div class="list-rows">${this.renderRows(t)}</div>
      ${s}`}renderRows(e){let t;return C(e,this.key,s=>{let i=this.groupOf?.(s),l=i!==void 0&&i!==t?a`<div class="list-group">${i}</div>`:o;return t=i,a`${l}${this.renderRow(s)}`})}renderRow(e){if(this.renderDetail===void 0)return a`<div class="list-row">${this.renderItem(e)}</div>`;let t=this.open.has(this.key(e));return a`<div class="list-row expandable ${t?"open":""}">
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
      ${t?a`<div class="list-detail">${this.renderDetail(e)}</div>`:o}
    </div>`}renderPager(e,t){let s=(this.cursors.length-1)*this.limit,i=t>0?s+1:0;return a`<div class="list-pager">
      <span class="list-count">${this.countLabel?.(e,t)??r("list.count",{from:i,to:s+t,total:e.total})}</span>
      <span class="spacer"></span>
      <button type="button" class="plain" ?disabled=${this.loading||this.cursors.length<=1} @click=${this.newer}>${r("list.newer")}</button>
      <button type="button" class="plain" ?disabled=${this.loading||(e.next??"")===""} @click=${this.older}>${r("list.older")}</button>
      <select aria-label=${r("list.page_size")} @change=${this.onLimit}>
        ${Ct.map(l=>a`<option value=${l} ?selected=${l===this.limit}>${r("list.per_page",{count:l})}</option>`)}
      </select>
    </div>`}};customElements.define("airlock-list",zt);var vr=400;function Pt(n){if(n===void 0||n==="null")return"";let e=Array.from(n);return e.length>vr?`${e.slice(0,vr).join("")} …`:n}async function ee(){let n=new Map;try{for(let e of(await X()).clients??[])e.name&&n.set(e.id,e.name)}catch{}return n}var Nt=class extends b{static properties={chain:{state:!0},names:{state:!0},confirm:{state:!0},busy:{state:!0},message:{state:!0},failure:{state:!0}};hold=new A(this);fetchList=e=>Ae(e);constructor(){super(),this.chain=void 0,this.names=new Map,this.confirm=0,this.busy=!1,this.message="",this.failure=""}static styles=[$,J,f`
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
    `];connectedCallback(){super.connectedCallback(),ee().then(e=>this.names=e)}reload(){this.renderRoot.querySelector("airlock-list")?.reload()}onError(){this.chain=void 0}onAnswer(e){let t=s=>s.map(i=>i.first).join();(this.chain===void 0||t(this.chain.segments)!==t(e.detail.segments??[]))&&this.hold.start(),this.chain={verified:e.detail.verified,broken:e.detail.broken??"",open:e.detail.open??[],unknown:e.detail.unknown??[],first:e.detail.first??0,last:e.detail.last??0,segments:e.detail.segments??[]}}clientLabel(e){return _(e,this.names.get(e))}render(){let e=[{name:"decision",label:r("audit.label.decision")},{name:"client",label:r("common.label.application")},{name:"tool",label:r("audit.label.tool")},{name:"event",label:r("audit.column.event")},{name:"rule",label:r("list.facet.rule")}];return a`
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
        .emptyLabel=${t=>this.emptyLabel(t)}
        .countLabel=${(t,s)=>this.countLabel(t,s)}
        .facetLabel=${(t,s)=>this.facetLabel(t,s.value)}
        @airlock-list-answer=${this.onAnswer}
        @airlock-list-error=${this.onError}
      ></airlock-list>
    `}countLabel(e,t){if(e.segments?.length)return r("audit.count",{shown:t,total:e.total,first:e.first??0,last:e.last??0})}emptyLabel(e){let t={first:e.first??0,last:e.last??0};return e.next?e.last?r("audit.empty_part",t):r("audit.empty_part_none"):e.broken?r("audit.empty_broken"):void 0}facetLabel(e,t){switch(e){case"client":return this.clientLabel(t);case"decision":return t?ce(t):"";case"event":return t?Re(t):""}return""}renderChain(e){if(e.broken)return a`${p("error",r("audit.broken.detail",{reason:e.broken}),r("audit.broken.title"))}${this.renderSegments(e.segments)}`;let t=e.unknown.length,s=e.open.length,i=e.segments.length>0?w("audit.intact_part",e.verified,{first:e.first,last:e.last}):w("audit.intact",e.verified);return a`<p class="ok">${i}</p>
      ${this.renderSegments(e.segments)}
      ${t>0?p("warning",a`${w("audit.unknown",t)} <a href="#/activity/audit?event=outcome_unknown">${r("audit.unknown.link")}</a>`,r("audit.unknown.title")):o}
      ${s>0?a`<p class="note">${w("audit.open",s,{records:e.open.map(l=>l.seq).join(", ")})}</p>`:o}`}async removeFiles(e){if(!(this.busy||this.hold.on)){if(this.confirm!==e){this.confirm=e,this.hold.start();return}this.confirm=0,this.busy=!0;try{await Bn(e),this.message=r("audit.remove.done",{last:e}),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}this.busy=!1,this.renderRoot.querySelector("airlock-list")?.reload()}}renderRemove(e){if(!e.last||e.state!=="unchecked"&&e.state!=="verified"&&e.state!=="broken")return a`<span></span>`;let t=e.last;return this.confirm!==t?a`<button class="plain" ?disabled=${this.busy||this.hold.on} @click=${()=>{this.removeFiles(t)}}>${r("audit.remove.button")}</button>`:a`<span></span>
      <div class="confirm" role="alert">
        <p>${r("audit.remove.confirm",{last:t})}</p>
        <button class="danger" ?disabled=${this.busy||this.hold.on} @click=${()=>{this.removeFiles(t)}}>${r("audit.remove.button_confirm")}</button>
        <button class="plain" @click=${()=>this.confirm=0}>${r("common.cancel")}</button>
      </div>`}renderSegments(e){if(e.length===0)return o;let t=e.filter(s=>s.state==="broken"||s.state==="missing");return a`${t.length>0?p("error",t.map(s=>a`<div>${wr(s)}: ${kr(s)}${s.reason?` (${s.reason})`:""}</div>`),r("audit.segments.wrong")):o}
      ${this.failure?p("error",this.failure):o}
      ${this.message?a`<p class="ok" role="status">${this.message}</p>`:o}
      <details class="segments">
        <summary>${w("audit.segments",e.filter(s=>s.file).length)}</summary>
        <p class="note">${r("audit.segments.note")}</p>
        ${C(e,s=>s.first,s=>a`<div class="segment">
              <span>${wr(s)}</span>
              <span>${s.from?a`${x(s.from)}${s.to?a` – ${x(s.to)}`:o}`:o}</span>
              <span>${s.bytes?r("audit.segments.size",{size:(s.bytes/(1<<20)).toFixed(1)}):""}</span>
              <span
                >${kr(s)}${(s.missing??[]).map(i=>a`<br />${r("audit.segments.gone_before",{first:i.first,last:i.last})}`)}</span
              >
              ${this.renderRemove(s)}
            </div>`)}
      </details>`}renderMark(e){switch(Ge(e)){case"announced":return a`<br /><small class="pair">${r("audit.mark.announced",{seq:e.pair?.seq??""})}</small>`;case"open":return a`<br /><small class="pair">${r("audit.mark.open")}</small>`;case"unknown":return a`<br /><small class="pair unknown">${r("audit.mark.unknown")}</small>`;case"outcome":return a`<br /><small class="pair">${r("audit.mark.outcome",{seq:e.intent??e.pair?.seq??""})}</small>`}return o}renderPair(e){let t=Ge(e);if(e.phase==="intent"){let l=e.pair?r("audit.pair.record_event",{seq:e.pair.seq,event:Re(e.pair.event)}):r("audit.pair.none");return a`<dt>${r("audit.label.outcome")}</dt>
        <dd class=${t==="unknown"?"unknown":""}>${l}</dd>`}let s=e.intent??e.pair?.seq;if(t==="alone"||s===void 0)return o;let i=Pt(e.pair?.arguments_shown);return a`<dt>${r("audit.label.announced")}</dt>
      <dd>${r("audit.pair.record",{seq:s})}</dd>
      ${i?a`<dt>${r("audit.label.announced_arguments")}</dt>
            <dd><code>${P(i)}</code></dd>`:o}`}renderRecord(e){return a`<div class="record ${Ge(e)}">
      <span>${e.seq}</span>
      <span title=${S(e.time)}>${x(e.time)}</span>
      <span
        >${Ze(e)}${this.renderMark(e)}${e.client?a`<br /><small>${this.clientLabel(e.client)}</small>`:o}</span
      >
      <span><bdi>${e.tool??""}</bdi></span>
      <span class=${e.decision==="deny"?"deny":""}
        >${e.decision?ce(e.decision):""}${e.omitted?` · ${r("audit.omitted",{count:e.omitted})}${fr(e)}`:""}</span
      >
    </div>`}renderDetail(e){let t=Pt(e.arguments_shown),s=e.rules??[];return a`<dl>
      ${this.renderPair(e)}
      ${e.carried?a`<dt>${r("audit.label.carried")}</dt>
            <dd>
              ${r("audit.pair.record_event",{seq:e.carried.seq,event:Re(e.carried.event)})}, ${x(e.carried.time)}
              ${e.carried.decision?a`<br />${ce(e.carried.decision)}`:o}
              ${e.carried.approver?a`<br />${r("approvals.label.decided_by")}: ${e.carried.approver}`:o}
              ${e.carried.result?a`<br /><bdi>${e.carried.result}</bdi>`:o}
              <br /><code>${P(Pt(e.carried.arguments_shown))}</code>
            </dd>`:o}
      ${t?a`<dt>${r("audit.label.arguments")}</dt>
            <dd><code>${P(t)}</code></dd>`:o}
      ${s.length>0?a`<dt>${r("common.label.rules")}</dt>
            <dd>${s.join(", ")}</dd>`:o}
      ${e.approver?a`<dt>${r("approvals.label.decided_by")}</dt>
            <dd>${e.approver}</dd>`:o}
      ${e.session?a`<dt>${r("audit.label.session")}</dt>
            <dd><code>${e.session}</code></dd>`:o}
      ${e.result?a`<dt>${r("audit.column.result")}</dt>
            <dd><bdi>${e.result}</bdi></dd>`:o}
      ${e.files?.length?a`<dt>${r("audit.label.files")}</dt>
            <dd>
              ${e.files.map(i=>a`<div>${gs(i)}${i.sha256?a`<br /><code>${i.sha256}</code>`:o}</div>`)}
            </dd>`:o}
      ${e.duration_ms?a`<dt>${r("audit.label.duration")}</dt>
            <dd>${r("audit.duration",{ms:e.duration_ms})}</dd>`:o}
      ${e.diff?a`<dt>${r("audit.label.diff")}</dt>
            <dd><code>${e.diff}</code></dd>`:o}
      ${e.rules_hash?a`<dt>${r("audit.label.rules_hash")}</dt>
            <dd><code>${e.rules_hash}</code></dd>`:o}
      <dt>${r("audit.label.hash")}</dt>
      <dd><code>${e.hash}</code></dd>
    </dl>`}};function wr(n){return n.last?r("audit.segments.records",{first:n.first,last:n.last}):r("audit.segments.from",{first:n.first})}function kr(n){switch(n.state){case"active":return r("audit.segments.active");case"unchecked":return r("audit.segments.unchecked");case"verified":return r("audit.segments.verified");case"broken":return r("audit.segments.broken");case"missing":return r("audit.segments.missing");case"removed":return r("audit.segments.removed",{by:n.by??"",record:n.record??""})}}function gs(n){let e=n.path===""||n.path==="."?r("audit.file.root"):y(n.path);return n.op==="list"?r("audit.file.list",{path:e,shown:n.shown??0,hidden:n.hidden??0}):r("audit.file.read",{path:e,bytes:n.bytes??0,redactions:n.redactions??0})}customElements.define("airlock-audit",Nt);var Dt=class extends b{static properties={header:{},collapsible:{type:Boolean}};constructor(){super(),this.header="",this.collapsible=!1}static styles=f`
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
  `;render(){return this.collapsible?a`<details>
        <summary><h3>${this.header}</h3></summary>
        <div class="content"><slot></slot></div>
      </details>`:a`${this.header?a`<h3>${this.header}</h3>`:null}
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",Dt);function Ht(n){let e=n.change;return et(e.kind,e.object??"",e.name_after||e.name_before||"")}var yr=["scene","script","automation"];function fs(n){let e=`changes.check.${n}`;return j(e)?r(e):n}function ms(n){let e=`list.change_state.${n}`;return j(e)?r(e):n}var jt=class extends b{static properties={names:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},confirm:{state:!0},revision:{attribute:!1},session:{attribute:!1},made:{state:!0},acts:{state:!0},actsUnread:{state:!0},cut:{state:!0}};reads=0;hold=new A(this);fetchList=e=>Et(e);constructor(){super(),this.names=new Map,this.failure="",this.message="",this.busy="",this.confirm="",this.revision=void 0,this.session=void 0,this.made=void 0,this.acts=[],this.actsUnread=!1,this.cut=void 0}static styles=[$,Ye,J,f`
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
  `];connectedCallback(){super.connectedCallback(),ee().then(e=>this.names=e)}willUpdate(e){e.has("session")&&(this.made=void 0,this.acts=[],this.actsUnread=!1,this.confirm="",this.message="",this.failure="")}updated(e){if(this.session!==void 0){(e.has("revision")||e.has("session"))&&this.load();return}e.has("revision")&&e.get("revision")!==void 0&&this.load()}load(){if(this.session!==void 0){this.loadSession(this.session);return}this.renderRoot.querySelector("airlock-list")?.reload()}async loadSession(e){let t=++this.reads;try{let[s,i]=await Promise.allSettled([Et(new URLSearchParams({session:e,limit:"200"})),jn(e)]);t===this.reads&&(this.made=s.status==="fulfilled"?s.value.items??[]:this.made,this.acts=i.status==="fulfilled"?i.value.acts:[],this.actsUnread=i.status==="rejected",this.hold.start());for(let l of[s,i])if(l.status==="rejected")throw l.reason}catch(s){this.failure=s instanceof Error?s.message:String(s)}}async undo(e){if(!(this.busy!==""||this.hold.on)){if(this.confirm!==e){this.confirm=e,this.hold.start();return}this.confirm="",this.busy=e;try{this.message=tt(await Ie(e)),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t),this.busy="",this.load()}}}async forget(e){if(this.busy!==""||this.hold.on)return;let t=`forget:${e.id}`;if(this.confirm!==t){this.confirm=t,this.hold.start();return}this.confirm="",this.busy=t;try{await Jn(e.id),this.message=r("changes.forget.done",{what:Ht(e)}),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s),this.busy="",this.load()}}renderForget(e){let t=`forget:${e.id}`;return this.confirm!==t?a`<button class="plain" ?disabled=${this.busy!==""||this.hold.on} @click=${()=>{this.forget(e)}}>
        ${this.busy===t?r("changes.button.forgetting"):r("changes.button.forget")}
      </button>`:a`<p class="confirm" role="alert">${r("changes.forget.confirm",{what:Ht(e)})}</p>
      <button class="danger" ?disabled=${this.busy!==""||this.hold.on} @click=${()=>{this.forget(e)}}>
        ${r("changes.button.forget_confirm")}
      </button>
      <button class="plain" @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`}clientLabel(e,t){return _(e,t||this.names.get(e))}render(){let e=[{name:"kind",label:r("list.facet.kind")},{name:"client",label:r("common.label.application")},{name:"tool",label:r("common.label.tool")},{name:"state",label:r("list.facet.state")}];return a`
      ${this.failure?p("error",this.failure):o}
      ${this.message?p("success",this.message):o}
      ${this.session===void 0?this.renderList(e):this.renderSession()}
    `}renderSession(){if(this.made===void 0)return o;let e=this.made.filter(l=>yr.includes(l.change.kind)),t=this.made.filter(l=>!yr.includes(l.change.kind));if(this.made.length+this.acts.length===0&&!this.actsUnread)return a`<p class="note">${r("session.no_changes")}</p>`;let s=l=>a`<div class="made">${this.renderChange(l)}</div>`,i=l=>C(l,d=>d.id,s);return a`${e.length===0?o:a`<h3>${r("session.made.acting")}</h3>${i(e)}`}
    ${t.length===0?o:a`${e.length+this.acts.length===0&&!this.actsUnread?o:a`<h3>${r("session.made.quiet")}</h3>`}${i(t)}`}
    ${this.acts.length===0?this.actsUnread?a`<h3>${r("session.made.acts")}</h3>
            <p class="warn">${r("session.acts_unread")}</p>`:o:a`<h3>${r("session.made.acts")}</h3>
          ${this.acts.map(l=>this.renderAct(l))}`}`}renderAct(e){let t=e.arguments_shown==="{}"?"":e.arguments_shown??"";return a`<div class="made">
      <strong><bdi>${e.tool}</bdi></strong> ${t?a`<code>${P(t)}</code>`:o}
      <br /><small><span title=${S(e.time)}>${x(e.time)}</span> · ${e.result.startsWith("ok:")?r("session.act.done"):y(e.result)||r("session.act.open")}</small>
    </div>`}renderList(e){return a`<p class="note">${r("changes.note")}</p>
      ${this.cut?p("warning",w("changes.cut",this.cut.count,{time:x(this.cut.last)})):o}
      <airlock-list
        view="changes"
        route="activity/changes"
        layout="chips"
        .empty=${r("changes.empty")}
        .facets=${e}
        .fetch=${this.fetchList}
        .key=${t=>t.id}
        .renderItem=${t=>this.renderChange(t)}
        .facetLabel=${(t,s)=>t==="client"?this.clientLabel(s.value,s.name):t==="state"?ms(s.value):t==="kind"?z(s.value):""}
        @airlock-list-answer=${t=>{this.cut=t.detail.cut,this.hold.start()}}
      ></airlock-list>
    `}renderChange(e){let t=e.change;return a`<section>
      <p>
        <strong>${mr(t)}</strong>
        ${e.failed?a`<span class="warn">${r("changes.not_made",{reason:y(e.failed)})}</span>`:e.undone?a`${r("changes.undone")} <span title=${S(e.undone.time)}>${x(e.undone.time)}</span>
                <small title=${e.undone.by}>${r("common.by",{name:e.undone.by_name||e.undone.by})}</small>`:e.forgotten?a`${r("changes.forgotten")}
                  <span title=${S(e.forgotten.time)}>${x(e.forgotten.time)}</span>
                  <small title=${e.forgotten.by}>${r("common.by",{name:e.forgotten.by_name||e.forgotten.by})}</small>`:o}
        ${e.unconfirmed?a`<span class="warn">${r("changes.unconfirmed",{reason:y(e.unconfirmed)})}</span>`:o}
        ${e.restored?a`<span class="warn">${r("changes.restored",{reason:y(e.restored)})}</span>`:o}
        <br /><small
          ><span title=${S(e.time)}>${x(e.time)}</span> ·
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
        ${nt(t)}
      </details>
      ${e.check&&e.check!=="as_left"?a`<p class=${e.undoable?"note":"warn"} title=${e.check_detail??""}>${fs(e.check)}</p>`:o}
      ${e.undoable?Xe({id:e.id,what:Ht(e),creation:t.creation,empties:t.undo_empties===!0,busy:this.busy,held:this.hold.on,confirm:this.confirm,press:()=>{this.undo(e.id)},cancel:()=>this.confirm=""}):o}
      ${e.forgettable?this.renderForget(e):o}
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td><bdi>${e.field}</bdi></td>
      <td>${e.in_before?a`<code>${P(e.before)}</code>`:o}</td>
      <td>${e.in_after?a`<code>${P(e.after)}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-changes",jt);function $r(n){return n!==void 0&&n!==""&&!n.startsWith("0001-")}function _r(n){return a`<span title=${S(n)}>${x(n)}</span>`}function xr(n){return`${n.entity_id} ${n.hash}`}var Ot=class extends b{static properties={list:{state:!0},names:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},rulesHash:{attribute:!1},pending:{attribute:!1}};request=0;hold=new A(this);constructor(){super(),this.list=void 0,this.names=new Map,this.error="",this.failure="",this.message="",this.busy=!1,this.rulesHash=void 0,this.pending=void 0}static styles=[$,f`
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
    `];connectedCallback(){super.connectedCallback(),ee().then(e=>this.names=e),this.load()}updated(e){(e.has("rulesHash")&&e.get("rulesHash")!==void 0||e.has("pending")&&e.get("pending")!==void 0)&&this.load()}async load(){let e=++this.request;try{let t=await Vn();if(e!==this.request)return;let s=i=>(i?.items??[]).map(xr).join(`
`);(this.list===void 0||s(this.list)!==s(t))&&this.hold.start(),this.list=t,this.error=""}catch(t){e===this.request&&(this.list=void 0,this.error=t instanceof Error?t.message:String(t))}}clientLabel(e){return _(e,this.names.get(e))}async acknowledge(e){if(!(this.busy||this.hold.on||e.length===0)){this.busy=!0;try{let t=await Kn(e.map(s=>({entity_id:s.entity_id,hash:s.hash})));this.message=r("opened.done",{count:t.acknowledged}),this.failure=""}catch(t){if(this.message="",this.failure=t instanceof Error?t.message:String(t),!(t instanceof _e))return}finally{this.busy=!1}await this.load()}}render(){let e=this.list?.items??[];return a`
      <div class="top">
        <button ?disabled=${this.busy} @click=${()=>{this.load()}}>${r("opened.load")}</button>
        ${e.length>0?a`<button ?disabled=${this.busy||this.hold.on} @click=${()=>{this.acknowledge(e)}}>
              ${r("opened.acknowledge_all")}
            </button>`:o}
      </div>
      ${this.error?p("error",this.error):o}
      ${this.failure?p("error",this.failure):o}
      ${this.message?p("success",this.message):o}
      <p class="note">${r("opened.note")}</p>
      ${this.list?.watch.skipped?p("warning",w("opened.skipped",this.list.watch.skipped)):o}
      ${this.list?this.renderWatch(this.list.watch,e.length):o}
      ${C(e,xr,t=>this.renderItem(t))}
    `}renderWatch(e,t){switch(e.state){case"watching":return t>0?o:a`<p>
          ${$r(e.since)?a`${r("opened.empty_since")} ${_r(e.since)}`:r("opened.empty")}
        </p>`;case"behind":return p("warning",a`${r("opened.state.behind")}${$r(e.behind_since)?a` ${r("opened.since")} ${_r(e.behind_since)}`:o}${e.error?a`<br /><small>${e.error}</small>`:o}`,r("opened.state.title"));case"unreadable":return p("error",a`${r("opened.state.unreadable")}${e.error?a`<br /><small>${e.error}</small>`:o}`,r("opened.state.title"));default:return p("info",r("opened.state.starting"),r("opened.state.title"))}}renderItem(e){return a`<section class="item">
      <p>
        <code>${e.entity_id}</code>${e.name?a` <strong><bdi>${e.name}</bdi></strong>`:o}
        ${e.new?a` <span class="new">${r("opened.new")}</span>`:o}
        ${e.area_name||e.area?a`<br /><small>${r("common.label.area")}: <bdi>${e.area_name||e.area}</bdi></small>`:o}
      </p>
      <ul>
        ${(e.openings??[]).map(t=>this.renderOpening(t))}
      </ul>
      <button ?disabled=${this.busy||this.hold.on} @click=${()=>{this.acknowledge([e])}}>${r("opened.acknowledge")}</button>
    </section>`}renderOpening(e){let t=e.rules??[];return a`<li>
      ${this.clientLabel(e.client)} · ${r("common.label.profile")}: ${e.profile} · ${H(e.class)}:
      ${D(e.before)} → <strong>${D(e.now)}</strong>
      ${t.length>0?a`<br /><small>${r("opened.rules",{rules:t.join(", ")})}</small>`:o}
    </li>`}};customElements.define("airlock-opened",Ot);function bs(n){switch(n){case"allowed":case"flagged":case"undecided":return r(`rules.written.state.${n}`)}return""}function vs(n){let e;return n.decision==="deny"?e=n.rules.length>0?r("written.denied",{rules:n.rules.join(", ")}):r("written.no_rule"):e=n.decision?Fe(n.decision):"",n.place&&(e+=` ${r("written.at",{place:y(n.place)})}`),e}function ws(n){let e=(n.view?.rows??[]).filter(t=>t.changed).map(t=>y(t.field));return e.length>0?r("written.changed_since_fields",{fields:e.join(", ")}):r("written.changed_since")}var qt=class extends b{static properties={names:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},confirm:{state:!0},rulesHash:{attribute:!1},revision:{attribute:!1}};hold=new A(this);fetchList=e=>se(e);constructor(){super(),this.names=new Map,this.failure="",this.message="",this.busy="",this.confirm="",this.rulesHash=void 0,this.revision=void 0}static styles=[$,Ye,J,f`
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
  `];connectedCallback(){super.connectedCallback(),ee().then(e=>this.names=e)}updated(e){(e.has("rulesHash")&&e.get("rulesHash")!==void 0||e.has("revision")&&e.get("revision")!==void 0)&&this.load()}load(){this.renderRoot.querySelector("airlock-list")?.reload()}onAnswer(e){this.hold.start();let t=e.detail.flagged;this.dispatchEvent(new CustomEvent("airlock-written-flagged",{detail:t,bubbles:!0,composed:!0}))}clientLabel(e,t){return _(e,t||this.names.get(e))}async undo(e){if(!(this.busy!==""||this.hold.on)){if(this.confirm!==e){this.confirm=e,this.hold.start();return}this.confirm="",this.busy=e;try{this.message=tt(await Ie(e)),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t),this.busy="",this.load()}}}render(){let e=[{name:"state",label:r("list.facet.state")},{name:"kind",label:r("list.facet.kind")},{name:"client",label:r("common.label.application")}];return a`
      <div class="top">
        <button ?disabled=${this.busy!==""} @click=${()=>this.load()}>${r("written.load")}</button>
      </div>
      ${this.failure?p("error",this.failure):o}
      ${this.message?p("success",this.message):o}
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
        .facetLabel=${(t,s)=>t==="client"?this.clientLabel(s.value,s.name):t==="kind"?z(s.value):t==="state"?bs(s.value):""}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}renderItem(e){let t=y(e.object||e.key||""),s=e.view?.name_after||e.view?.name_before||"";return a`<section class=${e.state}>
      <p>
        <strong
          >${s&&t?r("written.title_named",{kind:z(e.kind),name:y(s),what:t}):r("written.title",{kind:z(e.kind),what:t})}</strong
        >
        — <span class=${e.state==="flagged"?"warn":""}>${r(`written.state.${e.state}`)}</span>
        ${e.state==="flagged"||e.state==="undecided"?a`<br />${vs(e)}`:o}
        ${e.state==="undecided"&&e.reason?a`<br /><small><bdi>${e.reason}</bdi></small>`:o}
        <br /><small
          ><span title=${S(e.time)}>${x(e.time)}</span> ·
          ${this.clientLabel(e.client,e.client_name)} · ${e.tool}</small
        >
      </p>
      ${e.object?o:a`<p class="note">${r("written.object_unknown")}</p>`}
      ${e.changed_since?a`<p class="warn">${ws(e)}</p>`:o}
      ${e.state==="allowed"&&e.entities.length>0?a`<ul>
            ${e.entities.map(i=>a`<li>
                  <code>${i.id}</code>${i.name?` (${y(i.name)})`:""} ${i.use?Ke(i.use,i.id):""}
                  ${i.rules&&i.rules.length>0?a`<small>${i.rules.join(", ")}</small>`:o}
                </li>`)}
          </ul>`:o}
      ${e.view?a`<details>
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
                  ${e.view.rows.map(i=>this.renderRow(i))}
                </tbody>
              </table>
            </div>
          </details>`:o}
      ${e.changed_since?o:Xe({id:e.change,what:et(e.kind,e.object||e.key||"",s),creation:e.creation,empties:e.undo_empties===!0,busy:this.busy,held:this.hold.on,confirm:this.confirm,press:()=>{this.undo(e.change)},cancel:()=>this.confirm=""})}
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td><bdi>${e.field}</bdi></td>
      <td>${e.in_before?a`<code>${P(e.before)}</code>`:o}</td>
      <td>${e.in_after?a`<code>${P(e.after)}</code>`:o}</td>
    </tr>`}};customElements.define("airlock-written",qt);var ks=1e4;function ys(n){return n<60?r("common.age.seconds",{s:n}):r("common.age.minutes",{m:Math.floor(n/60),s:n%60})}function Ar(n,e){return[...n.map(t=>`waiting ${t.code}`),...e.map(t=>`grant ${t.grant}`)]}var Mt=class extends b{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;hold=new A(this);constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=[$,f`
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
  `];connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},ks)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([Ln(),X()]);if(e!==this.request)return;let i=this.waiting&&this.approved&&Ar(this.waiting,this.approved);(this.error!==""||!Ve(i,Ar(t.waiting,s.clients??[])))&&this.hold.start(),this.waiting=t.waiting,this.profiles=t.profiles,this.approved=s.clients??[],this.error=""}catch(t){e===this.request&&(this.error===""&&this.hold.start(),this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(!(this.busy!==""||this.hold.on)){this.busy=e;try{this.message=await t(),this.failure=""}catch(s){this.message="",this.failure=s instanceof Error?s.message:String(s)}finally{this.confirm="",await this.load(),this.busy="",this.hold.start()}}}decide(e,t){let s=t?this.chosen[e]??"":"";this.press(e,async()=>(await Cn(e,t,s),t?r("clients.done.approved",{profile:s}):r("clients.done.denied")))}still(){return this.busy!==""||this.hold.on}ask(e){this.still()||(this.confirm=e,this.hold.start())}revoke(e){this.press(e,async()=>(await Mn(e),r("clients.done.revoked")))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return a`
      ${this.error?p("error",this.error):o}
      ${this.failure?p("error",this.failure):o}
      ${this.message?p("success",this.message):o}
      ${this.waiting?this.renderWaiting(this.waiting):o}
      ${this.approved?this.renderApproved(this.approved):o}
    `}renderWaiting(e){return a`<h3>${r("clients.waiting.heading")}</h3>
      ${e.length===0?a`<p>${r("clients.waiting.empty")}</p>`:C(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return a`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${_(e.client_id,e.name)}</dd>
        <dt>${r("clients.label.identified_by")}</dt>
        <dd><bdi>${e.client_host}</bdi></dd>
        <dt>${r("clients.label.answer_to")}</dt>
        <dd>
          <bdi>${e.redirect_host}</bdi>${e.loopback?a` <span class="warn">${r("clients.loopback")}</span>`:o}
        </dd>
        <dt>${r("common.label.waiting_since")}</dt>
        <dd>${ys(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">${r("clients.note.approve_only")}</p>
      <label
        >${r("common.label.profile")}
        <select @change=${s=>this.onProfile(e.code,s)}>
          <option value="" ?selected=${t===""}>${r("clients.profile.choose")}</option>
          ${this.profiles.map(s=>a`<option value=${s} ?selected=${s===t}>${s}</option>`)}
        </select>
      </label>
      ${t!==""&&t!=="local"?a`<p class="note">${r("clients.note.remote")}</p>`:o}
      <button class="accent" ?disabled=${this.still()||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?r("common.sending"):r("common.approve")}
      </button>
      <button ?disabled=${this.still()} @click=${()=>this.decide(e.code,!1)}>${r("common.deny")}</button>
    </section>`}renderApproved(e){return a`<h3>${r("clients.approved.heading")}</h3>
      ${e.length===0?a`<p>${r("clients.approved.empty")}</p>`:C(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return a`<section>
      <dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${_(e.id,e.name)}</dd>
        <dt>${r("common.label.profile")}</dt>
        <dd>${e.profile}</dd>
        <dt>${r("clients.label.approved")}</dt>
        <dd title=${S(e.created)}>${x(e.created)}</dd>
        <dt>${r("clients.label.last_used")}</dt>
        <dd title=${S(e.last_used)}>${x(e.last_used)}</dd>
      </dl>
      ${e.unopened?a`<p class="warn">${r("clients.unopened")}</p>`:o}
      ${this.confirm===e.grant?a`<p>${r("clients.revoke.confirm")}</p>
            <button class="danger" ?disabled=${this.still()} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?r("common.sending"):r("clients.button.revoke")}
            </button>
            <button class="plain" ?disabled=${this.still()} @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`:a`<button ?disabled=${this.still()} @click=${()=>this.ask(e.grant)}>${r("clients.button.revoke_access")}</button>`}
    </section>`}};customElements.define("airlock-clients",Mt);function pe(n,e){return n.active&&(e.has("active")&&e.get("active")===!1||e.has("rulesHash")&&e.get("rulesHash")!==void 0&&e.get("rulesHash")!==n.rulesHash)}function Ft(n,e){return e&&e!==n?`${e} (${n})`:n}var $s=["area","domain",""],Wt=class extends b{static properties={active:{attribute:!1},rulesHash:{attribute:!1},clients:{state:!0},client:{state:!0},profile:{state:!0},klass:{state:!0},group:{state:!0},answer:{state:!0},explains:{state:!0},error:{state:!0}};reads=0;fetchList=e=>Fn(e);constructor(){super(),this.active=!1,this.rulesHash=void 0,this.clients=void 0,this.client="",this.profile="",this.klass="control",this.group="",this.answer=void 0,this.explains=new Map,this.error=""}static styles=[$,Qe,J,f`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}updated(e){pe(this,e)&&this.again()}async again(){await this.loadClients(),this.reads++;let e=[...this.explains.keys()];this.explains=new Map,this.renderRoot.querySelector("airlock-list")?.reload(),await Promise.all(e.map(t=>this.loadExplain(t)))}async loadClients(){try{let e=await Ue();if(this.clients=e.clients??[],this.error="",!this.clients.some(t=>t.id===this.client&&t.profile===this.profile)){let t=this.clients[0];this.client=t?.id??"",this.profile=t?.profile??"",this.explains=new Map,this.answer=void 0}}catch(e){this.clients=void 0,this.error=e instanceof Error?e.message:String(e)}}extra(){let e=new URLSearchParams({client:this.client,profile:this.profile,class:this.klass});return this.group!==""&&e.set("group",this.group),e}onAnswer(e){this.answer=e.detail}onChoice(e,t){let s=e.target.value;if(t==="client"){let i=this.clients?.[Number(s)];this.client=i?.id??"",this.profile=i?.profile??""}else t==="class"?this.klass=s:this.group=s;this.explains=new Map,this.answer=void 0}async loadExplain(e){let t=this.client,s=this.profile,i=this.reads,l=()=>t===this.client&&s===this.profile&&i===this.reads;try{let d=await Wn(e,t,s);l()&&(this.explains=new Map(this.explains).set(e,d))}catch(d){l()&&(this.explains=new Map(this.explains).set(e,d instanceof Error?d.message:String(d)))}}render(){if(this.clients===void 0)return this.error?p("error",this.error):o;if(this.clients.length===0)return a`<p>${r("in_force.no_client")}</p>`;let e=[{name:"effect",label:r("in_force.facet.effect")},{name:"area",label:r("common.label.area")},{name:"floor",label:r("in_force.label.floor")},{name:"domain",label:r("in_force.label.domain")},{name:"label",label:r("in_force.label.labels")}];return a`
      <form @submit=${t=>t.preventDefault()}>
        <label class="control"
          >${r("common.label.application")}
          <select @change=${t=>this.onChoice(t,"client")}>
            ${this.clients.map((t,s)=>a`<option value=${s} ?selected=${t.id===this.client&&t.profile===this.profile}>
                  ${_(t.id,t.name)}, ${t.profile}
                </option>`)}
          </select>
        </label>
        <label class="control"
          >${r("in_force.label.class")}
          <select @change=${t=>this.onChoice(t,"class")}>
            ${At.map(t=>a`<option value=${t} ?selected=${t===this.klass}>${H(t)}</option>`)}
          </select>
        </label>
        <label class="control"
          >${r("in_force.label.group")}
          <select @change=${t=>this.onChoice(t,"group")}>
            ${$s.map(t=>a`<option value=${t} ?selected=${t===this.group}>${r(`in_force.group.${t||"none"}`)}</option>`)}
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
        .facetLabel=${(t,s)=>t==="effect"&&s.value?D(s.value):""}
        .extra=${this.extra()}
        .fetch=${this.fetchList}
        .key=${t=>t.entity_id}
        .renderItem=${t=>this.renderRow(t)}
        .renderDetail=${t=>this.renderDetail(t)}
        .onExpand=${t=>{this.loadExplain(t.entity_id)}}
        .groupOf=${this.group===""?void 0:t=>this.groupOf(t)}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}renderMeta(e){return a`<dl class="meta">
      <dt>${r("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
      <dt>${r("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${r("in_force.label.list_tools")}</dt>
      <dd>${ue(e.list_runs)}</dd>
    </dl>`}groupOf(e){return this.group==="domain"?e.domain:e.area?Ft(e.area,e.area_name):r("in_force.group.no_area")}renderRow(e){let t=e.classes[this.klass];return a`<div class="entity-row">
      <span>${e.name?a`${e.name}<code>${e.entity_id}</code>`:a`<code>${e.entity_id}</code>`}</span>
      <span>${e.area?Ft(e.area,e.area_name):a`<span class="absent">—</span>`}</span>
      <span>${t?ue(t):a`<span class="absent">—</span>`}</span>
    </div>`}renderDetail(e){let t=this.explains.get(e.entity_id);return t===void 0?a`<p>${r("in_force.loading")}</p>`:typeof t=="string"?p("error",t):this.renderExplain(t)}renderExplain(e){let t=e.target,s=i=>(i??[]).length>0?(i??[]).join(", "):"—";return a`<section>
      <dl class="meta">
        <dt>${r("in_force.label.in_registry")}</dt>
        <dd>${t.in_registry?r("in_force.yes"):r("in_force.no")}</dd>
        <dt>${r("in_force.label.devices")}</dt>
        <dd>${s(t.devices)}</dd>
        <dt>${r("common.label.area")}</dt>
        <dd>${t.area?Ft(t.area,t.area_name):"—"}</dd>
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
      ${At.map(i=>{let l=e.row.classes[i];if(l===void 0)return o;let d=e.matches[i]??[];return a`<h4>${H(i)}: ${ue(l)}</h4>
          ${d.length===0?a`<p class="absent">${r("in_force.no_rule")}</p>`:a`<ul>
                ${d.map(c=>a`<li><code>${c.rule}</code>: ${Te(c.effect)}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",Wt);function st(n){return new URLSearchParams(n)}var Ut={announcements:"hide"},It=class extends b{static properties={active:{type:Boolean},counts:{state:!0},latest:{state:!0},error:{state:!0}};request=0;constructor(){super(),this.active=!1,this.counts=void 0,this.latest=void 0,this.error=""}static styles=[$,f`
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
  `];updated(e){e.has("active")&&this.active&&this.load(),(e.has("error")||e.has("counts")&&e.get("counts")===void 0)&&Je()}async load(){let e=++this.request;try{let[t,s,i,l,d]=await Promise.all([ie(),se(st({limit:"1"})),Ae(st({event:"tool_call",limit:"1",...Ut})),Ae(st({limit:"5",...Ut})),ae()]);if(e!==this.request)return;let c=(i.facets?.decision??[]).find(h=>h.value==="deny")?.count??0;this.counts={waiting:(t.approvals??[]).length,flagged:s.flagged,written:s.total,calls:i.total,denied:c,rules:d.count},this.latest=l.items??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}render(){return a`
      ${this.error?p("error",this.error):o}
      ${this.counts?this.renderCounts(this.counts):o}
      <airlock-card .header=${r("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${r("overview.latest")}>
        ${this.latest?this.renderLatest(this.latest):o}
        <a href="#/activity/audit">${r("overview.to_activity")}</a>
      </airlock-card>
    `}renderCounts(e){let t=(s,i,l,d=!1)=>a`<a class="tile ${d?"warn":""}" href=${s}
        ><span class="number">${i}</span><span class="label">${l}</span></a
      >`;return a`<div class="tiles">
      ${t("#/approvals",e.waiting,w("overview.waiting",e.waiting),e.waiting>0)}
      ${t("#/activity/written?state=flagged",e.flagged,w("overview.flagged",e.flagged,{total:e.written}),e.flagged>0)}
      ${t(`#/activity/audit?${st({event:"tool_call",...Ut}).toString()}`,e.calls,w("overview.calls",e.calls))}
      ${t("#/activity/audit?event=tool_call&decision=deny",e.denied,w("overview.denied",e.denied))}
      ${t("#/rules",e.rules,w("overview.rules",e.rules))}
    </div>`}renderLatest(e){return e.length===0?a`<p>${r("audit.empty")}</p>`:a`<ul>
      ${e.map(t=>a`<li>
            <span title=${S(t.time)}>${x(t.time)}</span>
            <span>${Ze(t)}${t.client?a`<br /><small>${t.client}</small>`:o}</span>
            <span>${t.tool??""}</span>
            <span class=${t.decision==="deny"?"deny":""}>${t.decision?ce(t.decision):""}</span>
          </li>`)}
    </ul>`}};customElements.define("airlock-overview",It);function Sr(n,e,t=50){let s=new URLSearchParams({kind:n,limit:String(t)});return e&&s.set("q",e),E(`api/v1/names?${s.toString()}`)}function Er(n,e){let t=new URLSearchParams({kind:n});for(let s of e)t.append("ids",s);return E(`api/v1/names?${t.toString()}`)}async function Rr(){return(await ae()).classes}var ge=["entities","domains","devices","areas","floors","labels","device_classes","integrations","entity_categories","statistics"],it=["allow","ask","deny"],U=class extends Error{};function V(n){return typeof n=="object"&&n!==null&&!Array.isArray(n)}function at(n){let e;try{e=JSON.parse(n)}catch(s){throw new U(s instanceof Error?s.message:String(s))}if(!V(e))throw new U("the rule set is not an object");let t=e.rules??[];if(!Array.isArray(t)||!t.every(s=>V(s)))throw new U("rules is not a list of objects");return e.rules=t,{set:e,rules:t}}function Lr(n){return n.set.rules=n.rules,JSON.stringify(n.set,null,2)}function L(n,e){let t=n[e];return typeof t=="string"?t:""}function Cr(n){let e=[];for(let t of["clients","subject","except"])t in n&&!V(n[t])&&e.push(t);return"classes"in n&&!Array.isArray(n.classes)&&e.push("classes"),e}function Bt(n,e){let t=n[e];return V(t)?t:void 0}function zr(n,e){if(e in n&&!V(n[e]))throw new U(`${e} is not an object; edit the rule as text`);let t=Bt(n,e);if(t)return t;let s={};return n[e]=s,s}function fe(n,e,t){let s=Bt(n,e)?.[t];return Array.isArray(s)?s.filter(i=>typeof i=="string"):[]}function Pr(n,e,t,s){let i=zr(n,e),l=i[t],c=[...Array.isArray(l)?l.filter(h=>typeof h!="string"):[],...s];c.length===0?delete i[t]:i[t]=c}function me(n,e){return Bt(n,e)?.all===!0}function Nr(n,e){return me(n,e)?[]:ge.filter(t=>fe(n,e,t).length>0)}function Dr(n,e,t){let s=zr(n,e);t?s.all=!0:delete s.all}function Le(n){return typeof n=="string"?n===""?[]:[n]:Array.isArray(n)?n.filter(e=>typeof e=="string"):[]}function Ce(n){let e=n.clients;if(V(e)){let t=Le(e.client);if(t.length>0)return{kind:"client",clients:t};let s=Le(e.profile);if(s.length>0)return{kind:"profile",profiles:s}}return{kind:"every"}}function Tr(n){return n.length===1?n[0]:n}function Hr(n,e){if("clients"in n&&!V(n.clients))throw new U("clients is not an object; edit the rule as text");if(e.kind==="client"&&e.clients.length===0||e.kind==="profile"&&e.profiles.length===0)throw new U("a rule names at least one client or profile");let t=n.clients,s=V(t)?t:{};delete s.client,delete s.profile,e.kind==="client"?s.client=Tr(e.clients):e.kind==="profile"&&(s.profile=Tr(e.profiles)),n.clients=s}function te(n){let e=n.classes;return Array.isArray(e)?e.filter(t=>typeof t=="string"):[]}function jr(n,e){if("classes"in n&&!Array.isArray(n.classes))throw new U("classes is not a list; edit the rule as text");let t=n.classes,s=Array.isArray(t)?t.filter(i=>typeof i!="string"):[];n.classes=[...s,...e]}function Or(n,e){let t=new Set(n.rules.map(l=>L(l,"id"))),s=e.toLowerCase().normalize("NFKD").replace(/[^a-z0-9]+/g,"-").replace(/^-+|-+$/g,"")||"rule",i=s;for(let l=2;t.has(i);l++)i=`${s}-${l}`;return{id:i,name:e,enabled:!1,clients:{},subject:{},except:{},classes:[],effect:"deny"}}var Jt=oe(class extends I{constructor(n){if(super(n),n.type!==W.PROPERTY&&n.type!==W.ATTRIBUTE&&n.type!==W.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!ar(n))throw Error("`live` bindings can only contain a single expression")}render(n){return n}update(n,[e]){if(e===N||e===o)return e;let t=n.element,s=n.name;if(n.type===W.PROPERTY){if(e===t[s])return N}else if(n.type===W.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(s))return N}else if(n.type===W.ATTRIBUTE&&t.getAttribute(s)===e+"")return N;return de(n),e}});var Vt=class extends b{static properties={kind:{type:String},ids:{attribute:!1},label:{type:String},named:{state:!0},offered:{state:!0},more:{state:!0},marked:{state:!0},query:{state:!0},failure:{state:!0}};timer;asked=0;constructor(){super(),this.kind="entities",this.ids=[],this.label="",this.named=new Map,this.offered=[],this.more=0,this.marked=-1,this.query="",this.failure=""}static styles=[$,f`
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
    ul li button.marked,
    ul li button:focus {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .alert {
      margin-top: var(--ha-space-1, 4px);
    }
  `];willUpdate(e){e.has("kind")&&e.get("kind")!==void 0&&(this.named=new Map,this.offer([],0),this.query="")}updated(e){(e.has("ids")||e.has("kind"))&&this.loadNamed(),e.has("marked")&&this.marked>=0&&this.renderRoot.querySelector("button.marked")?.scrollIntoView({block:"nearest"})}disconnectedCallback(){super.disconnectedCallback(),clearTimeout(this.timer)}async loadNamed(){let e=this.ids.filter(t=>!this.named.has(t));if(e.length!==0)try{let t=await Er(this.kind,e),s=new Map(this.named);for(let i of t.items)s.set(i.id,i);this.named=s,this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}}type(e){this.query=e.target.value,this.marked=-1,clearTimeout(this.timer),this.timer=setTimeout(()=>{this.search()},250)}async search(){let e=++this.asked,t=this.query.trim();if(!t){this.offer([],0);return}try{let s=await Sr(this.kind,t,20);e===this.asked&&(this.offer(s.items.filter(i=>!this.ids.includes(i.id)),s.total-s.items.length),this.failure="")}catch(s){e===this.asked&&(this.failure=s instanceof Error?s.message:String(s))}}offer(e,t){this.offered=e,this.more=t,this.marked=-1}emit(e){this.dispatchEvent(new CustomEvent("ids-change",{detail:e}))}add(e){this.named=new Map(this.named).set(e.id,e),this.query="",this.offer([],0),this.emit([...this.ids,e.id])}key(e){if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault(),this.marked=Math.max(-1,Math.min(this.offered.length-1,this.marked+(e.key==="ArrowDown"?1:-1)));return}if(e.key!=="Enter")return;e.preventDefault();let t=this.offered[this.marked];if(t){this.add(t);return}let s=this.query.trim();s&&!this.ids.includes(s)&&(this.query="",this.offer([],0),this.emit([...this.ids,s]))}counts(){return this.kind!=="statistics"}amount(e){let t=w("rules.form.count",e.count);return e.series?`${t} · ${w("rules.form.series",e.series)}`:t}render(){return a`
      ${this.ids.length>0?a`<div class="chips">
            ${this.ids.map(e=>{let t=this.named.get(e),s=t!==void 0&&!t.known;return a`<span class="chip ${s?"unknown":""}">
                ${t?.name?a`${t.name} <span class="id">${e}</span>`:a`<span class="id">${e}</span>`}
                ${s?a`<small>${r("rules.form.unknown")}</small>`:t&&this.counts()?a`<small>${this.amount(t)}</small>`:o}
                <button
                  aria-label=${r("rules.form.remove",{id:e})}
                  @click=${()=>this.emit(this.ids.filter(i=>i!==e))}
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
        role="combobox"
        aria-expanded=${this.offered.length>0?"true":"false"}
        aria-controls="offered"
        aria-activedescendant=${this.marked>=0?`offered-${this.marked}`:o}
      />
      ${this.offered.length>0?a`<ul id="offered" role="listbox" aria-label=${this.label}>
            ${this.offered.map((e,t)=>a`<li role="none">
                  <button
                    id=${`offered-${t}`}
                    role="option"
                    aria-selected=${t===this.marked?"true":"false"}
                    class=${t===this.marked?"marked":""}
                    @click=${()=>this.add(e)}
                  >
                    ${e.name||e.id} ${e.name?a`<span class="id">${e.id}</span>`:o}
                    ${this.counts()?a`· ${this.amount(e)}`:o}
                  </button>
                </li>`)}
          </ul>`:o}
      ${this.more>0?a`<small>${w("rules.form.more",this.more)}</small>`:o}
      ${this.failure?p("error",this.failure):o}
    `}};customElements.define("airlock-name-picker",Vt);var ot={entities:"rules.form.list.entities",domains:"rules.form.list.domains",devices:"rules.form.list.devices",areas:"rules.form.list.areas",floors:"rules.form.list.floors",labels:"rules.form.list.labels",device_classes:"rules.form.list.device_classes",integrations:"rules.form.list.integrations",entity_categories:"rules.form.list.entity_categories",statistics:"rules.form.list.statistics"},Kt=class extends b{static properties={rule:{attribute:!1},classes:{attribute:!1},clients:{attribute:!1},adding:{state:!0},confirmRemove:{state:!0}};hold=new A(this);constructor(){super(),this.rule=void 0,this.classes=[],this.clients=[],this.adding={subject:[],except:[]},this.confirmRemove=!1}static styles=[$,f`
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
  `];willUpdate(e){e.has("rule")&&(this.adding={subject:[],except:[]},this.confirmRemove=!1)}edited(){this.requestUpdate(),this.dispatchEvent(new CustomEvent("rule-edit"))}render(){let e=this.rule;if(!e)return a`<p class="note">${r("rules.form.none")}</p>`;let t=Cr(e);return t.length>0?a`<p class="stop">${r("rules.form.malformed",{fields:t.join(", ")})}</p>`:a`
      <fieldset>
        <label class="title" for="name">${r("rules.form.name")}</label>
        <input
          id="name"
          type="text"
          .value=${L(e,"name")}
          @input=${s=>{e.name=s.target.value,this.edited()}}
        />
        <div class="note">${r("rules.form.id")} <span class="id">${L(e,"id")}</span></div>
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
        aria-disabled=${this.hold.on}
        @click=${()=>{if(!this.hold.on){if(!this.confirmRemove){this.confirmRemove=!0,this.hold.start();return}this.confirmRemove=!1,this.dispatchEvent(new CustomEvent("rule-remove"))}}}
      >
        ${this.confirmRemove?r("rules.form.remove_confirm"):r("rules.form.remove_rule")}
      </button>
    `}renderWhom(e){let t=Ce(e),s=["local","remote"],i=[...new Map(this.clients.map(u=>[u.id,u.name])).entries()],l=new Set(this.clients.filter(u=>u.profile==="remote").map(u=>u.id)),d=t.kind==="profile"?t.profiles:[],c=t.kind==="client"?t.clients:[],h=(u,g,v)=>{if(v)return u.includes(g)?u:[...u,g];let k=u.filter(R=>R!==g);return k.length>0?k:u},m=(u,g)=>u.every(v=>v===g);return a`<fieldset>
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
          ?disabled=${t.kind!=="client"&&i.length===0}
          @click=${()=>{let u=i[0]?.[0];t.kind!=="client"&&u!==void 0&&this.setWhom({kind:"client",clients:[u]})}}
        >
          ${r("rules.form.whom.client")}
        </button>
      </div>
      ${t.kind==="profile"?a`<div role="group" aria-label=${r("rules.form.whom.profile")}>
            ${[...new Set([...s,...d])].map(u=>a`<label class="checks"
                  ><input
                    type="checkbox"
                    .checked=${Jt(d.includes(u))}
                    ?disabled=${m(d,u)}
                    @change=${g=>this.setWhom({kind:"profile",profiles:h(d,u,g.target.checked)})}
                  />
                  ${u}</label
                >`)}
          </div>`:o}
      ${t.kind==="client"?a`<div role="group" aria-label=${r("rules.form.whom.client")}>
            ${[...c.filter(u=>!i.some(([g])=>g===u)).map(u=>[u,u]),...i].map(([u,g])=>a`<label class="checks"
                  ><input
                    type="checkbox"
                    .checked=${Jt(c.includes(u))}
                    ?disabled=${m(c,u)}
                    @change=${v=>this.setWhom({kind:"client",clients:h(c,u,v.target.checked)})}
                  />
                  ${_(u,g===u?"":g)}${l.has(u)?a` <span class="note">${r("rules.form.whom.remote_grant")}</span>`:o}</label
                >`)}
          </div>`:o}
    </fieldset>`}setWhom(e){this.rule&&(Hr(this.rule,e),this.edited())}renderSelector(e,t){let s=ge.filter(c=>fe(e,t,c).length>0||this.adding[t].includes(c)),i=ge.filter(c=>!s.includes(c)),l=me(e,t),d=Nr(e,t);return a`<fieldset>
      <legend>${t==="subject"?r("rules.form.subject"):r("rules.form.except")}</legend>
      <label class="checks">
        <input
          type="checkbox"
          .checked=${l}
          @change=${c=>{Dr(e,t,c.target.checked),this.edited()}}
        />
        ${r("rules.form.all")}
      </label>
      ${C(s,c=>c,c=>a`<div class="list">
          <label class="title">${r(ot[c])}</label>
          <airlock-name-picker
            .kind=${c}
            .ids=${fe(e,t,c)}
            .label=${r(ot[c])}
            @ids-change=${h=>{Pr(e,t,c,h.detail),this.edited()}}
          ></airlock-name-picker>
        </div>`)}
      ${i.length>0?a`<select
            aria-label=${t==="subject"?r("rules.form.add_condition"):r("rules.form.add_exception")}
            @change=${c=>{let h=c.target,m=h.value;h.value="",m&&(this.adding={...this.adding,[t]:[...this.adding[t],m]})}}
          >
            <option value="">
              ${t==="subject"?r("rules.form.add_condition"):r("rules.form.add_exception")}
            </option>
            ${i.map(c=>a`<option value=${c}>${r(ot[c])}</option>`)}
          </select>`:o}
      ${d.length>1?a`<p class="note">
            ${r(t==="subject"?"rules.form.only_all":"rules.form.except_only_all",{kinds:d.map(c=>r(ot[c])).join(", ")})}
          </p>`:o}
    </fieldset>`}renderClasses(e){let t=te(e),s=[...this.classes.map(i=>i.class),...t.filter(i=>!this.classes.some(l=>l.class===i))];return a`<fieldset>
      <legend>${r("rules.form.classes")}</legend>
      <div class="checks">
        ${s.map(i=>a`<label>
            <input
              type="checkbox"
              .checked=${t.includes(i)}
              @change=${l=>{let d=l.target.checked;jr(e,d?[...t,i]:t.filter(c=>c!==i)),this.edited()}}
            />
            ${H(i)}
          </label>`)}
      </div>
      ${this.closedToRemote(e,t)?a`<p class="note">${r("rules.form.remote_closed")}</p>`:o}
    </fieldset>`}closedToRemote(e,t){let s=Ce(e);return s.kind==="profile"&&s.profiles.includes("remote")&&t.some(i=>this.classes.find(l=>l.class===i)?.local_only??!1)}renderEffect(e){let t=L(e,"effect"),s=te(e),i=l=>s.every(d=>this.classes.find(c=>c.class===d)?.effects.includes(l)??!0);return a`<fieldset>
      <legend>${r("rules.form.effect")}</legend>
      <div class="seg" role="group">
        ${it.map(l=>a`<button
            aria-pressed=${t===l}
            title=${i(l)?"":r("rules.form.effect_refused")}
            @click=${()=>{e.effect=l,this.edited()}}
          >
            ${D(l)}${i(l)?"":" *"}
          </button>`)}
      </div>
      ${i(t)?o:a`<div class="note stop">${r("rules.form.effect_refused")}</div>`}
      ${this.wholeRefused(e)?a`<div class="note stop">${r("rules.form.whole_refused")}</div>`:o}
    </fieldset>`}wholeRefused(e){if(!te(e).some(l=>this.classes.find(d=>d.class===l)?.whole??!1))return!1;let s=e.except,i=typeof s=="object"&&s!==null&&Object.keys(s).length>0;return!me(e,"subject")||i}};customElements.define("airlock-rule-form",Kt);var Zt="Read everything";function ne(n){return n instanceof Error?n.message:String(n)}function dt(n,e){let t=me(n,e)?[r("rules.form.all")]:[];for(let s of ge){let i=fe(n,e,s);i.length>0&&t.push(`${r(_s(s))}: ${i.join(", ")}`)}return t.join(` ${r("rules.and")} `)}function lt(n){let e=Le(n.clients.client),t=Le(n.clients.profile),s=e.length>0?r(e.length>1?"rules.whom.clients":"rules.whom.client",{client:e.map(c=>_(c)).join(", ")}):t.length>0?r(t.length>1?"rules.whom.profiles":"rules.whom.profile",{profile:t.join(", ")}):r("rules.whom.every"),i=n,l=dt(i,"except"),d=r("rules.summary",{name:y(n.name||n.id),id:n.id,selects:[dt(i,"subject")||"—",...l?[r("rules.column.except",{except:l})]:[]].join("; "),effect:D(n.effect),classes:n.classes.map(H).join(", "),whom:s});return n.enabled?d:r("rules.summary.off",{summary:d})}function Mr(n,e){let t=`preset.${n.id}.${e}`;return j(t)?r(t):n[e]}function _s(n){return`rules.form.list.${n}`}var Gt=class extends b{static properties={active:{attribute:!1},set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0},mode:{state:!0},selected:{state:!0},search:{state:!0},effectShown:{state:!0},classShown:{state:!0},changedOnly:{state:!0},offered:{state:!0},clients:{state:!0}};hold=new A(this);wasDraft=!1;constructor(){super(),this.active=!1,this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1,this.mode="form",this.selected="",this.search="",this.effectShown="",this.classShown="",this.changedOnly=!1,this.offered=[],this.clients=[]}static styles=[$,Tt,f`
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
  `];connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets(),this.loadForm()}async loadForm(){try{this.offered=await Rr(),this.clients=(await X()).clients}catch(e){this.error=ne(e)}}updated(e){pe(this,e)&&this.loadForm();let t=this.set!==void 0&&!this.set.broken&&this.draft!==this.set.text;t!==this.wasDraft&&(this.wasDraft=t,this.dispatchEvent(new CustomEvent("airlock-rules-draft",{detail:t,bubbles:!0,composed:!0})))}async load(e){try{let t=await ae();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=ne(t)}}async loadPresets(){try{this.presets=(await rr()).presets}catch(e){this.error=ne(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await Xn(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=ne(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||this.hold.on||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply",this.hold.start();return}this.busy=!0,this.confirm="";try{let t=await er(this.set.hash,this.checkedText,e.shown);this.message=w("rules.done.applied",t.count),this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=ne(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||this.hold.on||!this.set)){if(this.confirm!==e){this.confirm=e,this.hold.start();return}this.busy=!0,this.confirm="";try{e==="accept"?(await tr(this.set.hash),this.message=r("rules.done.accepted")):(await nr(),this.message=r("rules.done.reset",{name:Zt})),this.failure="",this.changed()}catch(t){this.failure=ne(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure=r("rules.preset.not_json");return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure=r("rules.preset.no_list");return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=r("rules.preset.added",{name:e.name})}render(){return a`
      ${this.error?p("error",this.error):o}
      ${this.failure?p("error",this.failure):o}
      ${this.message?p("success",this.message):o}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):o}
    `}renderBroken(e){return a`
      ${p("error",e.broken,r("rules.broken.title"))}
      ${e.acceptable?a`<p>${r("rules.broken.acceptable")}</p>
            <pre>${e.text}</pre>
            <button class=${this.confirm==="accept"?"danger":""} ?disabled=${this.busy} aria-disabled=${this.hold.on} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?r("rules.button.accept_confirm"):r("rules.button.accept")}
            </button>`:e.text?a`<p>${r("rules.broken.unusable")}</p>
              <pre>${e.text}</pre>`:o}
      <button class=${this.confirm==="reset"?"danger":""} ?disabled=${this.busy} aria-disabled=${this.hold.on} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?r("rules.button.reset_confirm",{name:Zt}):r("rules.button.reset",{name:Zt})}
      </button>
      ${this.confirm?a`<button class="plain" @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`:o}
    `}renderEditor(e){let t=this.draft!==e.text,s,i="";try{s=at(this.draft)}catch(d){i=ne(d)}let l=this.mode==="form"&&s!==void 0;return a`
      <div class="toolbar">
        <p>${w("rules.in_force",e.count)}</p>
        <span class="grow"></span>
        <div class="seg" role="group" aria-label=${r("rules.mode.label")}>
          <button aria-pressed=${this.mode==="form"} @click=${()=>this.mode="form"}>${r("rules.mode.form")}</button>
          <button aria-pressed=${this.mode==="text"} @click=${()=>this.mode="text"}>${r("rules.mode.text")}</button>
        </div>
        ${s?a`<button @click=${()=>this.addRule()}>${r("rules.button.new")}</button>`:o}
      </div>
      ${this.mode==="form"&&i?p("error",r("rules.form.unreadable",{error:i})):o}
      ${l&&s?this.renderForm(e,s):this.renderText()}
      <div class="bar" role="region" aria-label=${r("rules.bar.label")}>
        ${t?a`<span class="chip dense draft">${r("rules.bar.draft")}</span>
              <span>${s?this.draftSummary(e,s):r("rules.bar.text_only")}</span>`:a`<span class="note">${r("rules.bar.none")}</span>`}
        <span class="grow"></span>
        <button class="plain" ?disabled=${this.busy||!t} @click=${()=>{this.load(!0)}}>${r("rules.button.discard")}</button>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>${r("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens?"danger":"accent"}
          ?disabled=${this.busy||!this.applicable()}
          aria-disabled=${this.hold.on}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?r("rules.button.apply_confirm"):r("rules.button.apply")}
        </button>
        ${this.confirm?a`<button class="plain" @click=${()=>this.confirm=""}>${r("common.cancel")}</button>`:o}
      </div>
      <p class="note">
        ${r("rules.note.apply")}
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):o} ${this.renderPresets()}
    `}renderText(){return a`<label for="draft" class="note">${r("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>`}inForceRules(e){let t=new Map;try{for(let s of at(e.text).rules)t.set(L(s,"id"),JSON.stringify(s))}catch{}return t}draftSummary(e,t){let s=this.inForceRules(e),i=new Set(t.rules.map(c=>L(c,"id"))),l=0;for(let c of t.rules)s.get(L(c,"id"))!==JSON.stringify(c)&&l++;let d=[...s.keys()].filter(c=>!i.has(c)).length;return w("rules.bar.summary",l,{removed:d})}rewrite(e){this.draft=Lr(e)+`
`,this.confirm=""}addRule(){let e;try{e=at(this.draft)}catch{return}let t=Or(e,r("rules.form.new_name"));e.rules.push(t),this.rewrite(e),this.selected=L(t,"id"),this.mode="form"}renderForm(e,t){let s=this.inForceRules(e),i=this.search.trim().toLowerCase(),l=t.rules.filter(c=>i&&!JSON.stringify(c).toLowerCase().includes(i)||this.effectShown&&L(c,"effect")!==this.effectShown||this.classShown&&!te(c).includes(this.classShown)?!1:!this.changedOnly||s.get(L(c,"id"))!==JSON.stringify(c)),d=t.rules.find(c=>L(c,"id")===this.selected);return a`
      <div class="filters">
        <input
          aria-label=${r("rules.filter.search")}
          placeholder=${r("rules.filter.search")}
          .value=${this.search}
          @input=${c=>this.search=c.target.value}
        />
        <select aria-label=${r("rules.filter.effect")} @change=${c=>this.effectShown=c.target.value}>
          <option value="">${r("rules.filter.effect_all")}</option>
          ${it.map(c=>a`<option value=${c} ?selected=${this.effectShown===c}>${D(c)}</option>`)}
        </select>
        <select aria-label=${r("rules.filter.class")} @change=${c=>this.classShown=c.target.value}>
          <option value="">${r("rules.filter.class_all")}</option>
          ${this.offered.map(c=>a`<option value=${c.class} ?selected=${this.classShown===c.class}>${H(c.class)}</option>`)}
        </select>
        <label class="check">
          <input type="checkbox" .checked=${this.changedOnly} @change=${c=>this.changedOnly=c.target.checked} />
          ${r("rules.filter.changed")}
        </label>
        <span class="note">${w("rules.filter.count",t.rules.length,{shown:l.length})}</span>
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
    `}renderRuleRow(e,t,s){let i=L(e,"id"),l=t.get(i),d=l===void 0?r("rules.mark.added"):l!==JSON.stringify(e)?r("rules.mark.changed"):"",c=Ce(e),h=c.kind==="client"?r(c.clients.length>1?"rules.whom.clients":"rules.whom.client",{client:c.clients.map(u=>_(u,this.clients.find(g=>g.id===u)?.name)).join(", ")}):c.kind==="profile"?r(c.profiles.length>1?"rules.whom.profiles":"rules.whom.profile",{profile:c.profiles.join(", ")}):r("rules.whom.every"),m=dt(e,"except");return a`<tr class=${i===this.selected?"selected":e.enabled===!0?"":"off"} title=${i}>
      <td>
        <input
          type="checkbox"
          role="switch"
          aria-label=${`${r("rules.column.on")}: ${L(e,"name")||i}`}
          .checked=${e.enabled===!0}
          @change=${u=>{e.enabled=u.target.checked,this.rewrite(s)}}
        />
      </td>
      <td>
        <button class="link" @click=${()=>this.selected=i}>${L(e,"name")||i}</button>
        ${d?a`<span class="chip dense draft">${d}</span>`:o}
        <div class="id">${h}</div>
      </td>
      <td>${dt(e,"subject")||"—"}${m?a`<div class="note">${r("rules.column.except",{except:m})}</div>`:o}</td>
      <td>${te(e).map(H).join(", ")}</td>
      <td>${Te(L(e,"effect"))}</td>
    </tr>`}renderChecked(e){if(!e.valid)return p("error",r("rules.invalid",{error:e.error??""}));let t=e.rules,s=t.added.length+t.removed.length+t.changed.length===0;return a`
      <h3>${r("rules.checked.heading")}</h3>
      ${this.checkedText!==this.draft?p("error",r("rules.checked.edited")):o}
      ${e.stale?p("error",r("rules.checked.stale")):o}
      ${e.loosens?a`<p class="loosens">${r("rules.checked.loosens")}</p>`:o}
      ${s?a`<p>${r("rules.checked.none")}</p>`:o}
      ${t.added.length?a`<p>${r("rules.checked.added")}</p>
            <ul>
              ${t.added.map(i=>this.renderLine(lt(i.rule),i.loosens))}
            </ul>`:o}
      ${t.removed.length?a`<p>${r("rules.checked.removed")}</p>
            <ul>
              ${t.removed.map(i=>this.renderLine(lt(i.rule),i.loosens))}
            </ul>`:o}
      ${t.changed.length?a`<p>${r("rules.checked.changed")}</p>
            <ul>
              ${t.changed.map(i=>this.renderLine(a`${lt(i.before)}<br />→ ${lt(i.after)}`,i.loosens))}
            </ul>`:o}
      ${this.renderEffects(e)} ${this.renderWritten(e)}
    `}renderWritten(e){return e.written_unread?a`<p class="note">${r("rules.written.unread",{reason:e.written_unread})}</p>`:e.written.length===0?a`<p class="note">${r("rules.written.none")}</p>`:a`<p>${r("rules.written.some")}</p>
      <ul>
        ${e.written.map(t=>this.renderWrittenLine(t))}
      </ul>`}renderWrittenLine(e){let t=y(e.object||e.key||""),s=e.state==="flagged"?"loosens":"";return e.state==="undecided"?a`<li>
        ${r("written.title",{kind:z(e.kind),what:t})}:
        ${r("rules.written.undecided",{reason:y(e.reason??"")})}
        ${e.place?a`<br /><small>${r("written.at",{place:y(e.place)})}</small>`:o}
        <br /><small>${_(e.client,e.client_name)}</small>
      </li>`:a`<li>
      ${r("written.title",{kind:z(e.kind),what:t})}: ${r(`rules.written.state.${e.from}`)} →
      <span class=${s}>${r(`rules.written.state.${e.state}`)}</span>
      ${e.rules.length>0?a`<br /><small>${r("rules.written.rules",{rules:e.rules.join(", ")})}</small>`:o}
      ${e.place?a`<br /><small>${r("written.at",{place:y(e.place)})}</small>`:o}
      ${e.reason?a`<br /><small><bdi>${e.reason}</bdi></small>`:o}
      <br /><small>${_(e.client,e.client_name)}</small>
    </li>`}renderLine(e,t){return a`<li>${e}${t?a` <span class="loosens">${r("rules.checked.line_loosens")}</span>`:o}</li>`}renderEffects(e){return e.unread?a`<p class="note">${r("rules.effects.unread",{reason:e.unread})}</p>`:e.effects.length===0?a`<p class="note">${r("rules.effects.none")}</p>`:a`<p>${r("rules.effects.some")}</p>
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
      <p class="note">${r("rules.effects.note")}</p>`}renderEffect(e){let t=e.count-e.examples.length;return a`<tr>
      <td>${_(e.client.id)} <small>(${e.client.profile})</small></td>
      <td>${H(e.class)}</td>
      <td>${D(e.from)}</td>
      <td class=${e.loosens?"loosens":""}>${D(e.to)}</td>
      <td>
        ${t>0?r("rules.effects.more",{count:e.count,examples:e.examples.join(", "),more:t}):`${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`}renderPresets(){return this.presets.length===0?o:a`<h3>${r("rules.presets.heading")}</h3>
      <p class="note">${r("rules.presets.note")}</p>
      ${this.presets.map(e=>a`<p>
            <strong>${Mr(e,"name")}</strong>: ${Mr(e,"description")}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>${r("rules.presets.add")}</button>
          </p>`)}`}};customElements.define("airlock-rules",Gt);var Qt=oe(class extends I{constructor(){super(...arguments),this.key=o}render(n,e){return this.key=n,e}update(n,[e,t]){return e!==this.key&&(de(n),this.key=e),t}});var Yt=class extends b{static properties={state:{attribute:!1},revision:{attribute:!1},scope:{state:!0},numbers:{state:!0},apps:{state:!0},appsFailure:{state:!0},client:{state:!0},busy:{state:!0},confirm:{state:!0},failure:{state:!0},message:{state:!0},partly:{state:!0}};constructor(){super(),this.state=void 0,this.revision=0,this.apps=void 0,this.appsFailure="",this.scope={},this.numbers=void 0,this.client=void 0,this.busy=!1,this.confirm=!1,this.failure="",this.message="",this.partly=!1}static styles=[$,f`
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
    `];hold=new A(this);reads=0;again=!1;willUpdate(e){if(!e.has("state"))return;let t=e.get("state"),s=l=>l?.open?.id??l?.review?.id;s(t)!==s(this.state)&&(this.confirm=!1,this.hold.start());let i=t?.open?.used.writes!==this.state?.open?.used.writes;(i||this.again)&&this.reads++,this.again=i}async loadApps(){if(this.apps===void 0)try{this.apps=(await Hn()).apps,this.appsFailure=""}catch(e){this.appsFailure=e instanceof Error?e.message:String(e)}}async press(e){if(!(this.busy||this.hold.on)){this.busy=!0,this.confirm=!1,this.partly=!1;try{this.message=await e(),this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,this.dispatchEvent(new CustomEvent("airlock-session-changed",{bubbles:!0,composed:!0}))}}}open(e,t,s){e.preventDefault(),this.press(async()=>(await Dn(t,this.scope,s),this.scope={},this.numbers=void 0,this.client=void 0,""))}undoAll(e){if(!(this.busy||this.hold.on)){if(!this.confirm){this.confirm=!0,this.hold.start();return}this.press(async()=>{let t=await On(e);return this.partly=t.left>0||t.differs>0,this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0})),[w("session.undone",t.undone),...t.differs>0?[w("session.undone_differs",t.differs)]:[],...t.left>0?[w("session.undone_left",t.left)]:[]].join(" ")})}}render(){let e=this.state;return a`${this.failure?p("error",this.failure):o}
    ${this.message?p(this.partly?"warning":"success",this.message):o}
    ${e===void 0?o:e.open?Qt(e.open.id,this.renderOpen(e.open)):e.review?Qt(e.review.id,this.renderReview(e.review)):this.renderForm(e)}`}renderForm(e){if(e.clients.length===0)return a`<p>${r("session.about")}</p>
        <p class="note">${r("session.no_client")}</p>`;let t=this.client??(e.clients.length===1?e.clients[0]?.id:void 0),s=e.clients.find(u=>u.id===t)?.id??"",i=this.numbers??e.defaults,l=this.scope.apps??[],d=u=>a`<label class="tick">
      <input
        type="checkbox"
        .checked=${this.scope[u]??!1}
        @change=${g=>{this.client=s;let v=g.target.checked;this.scope={...this.scope,[u]:v,...u==="acting"&&!v?{existing:!1}:{}}}}
      />
      <span>${r(`session.scope.${u}`)}<br /><small>${r(`session.scope.${u}.about`)}</small></span>
    </label>`,c=u=>a`<label class="tick">
      <input
        type="checkbox"
        .checked=${l.includes(u.slug)}
        @change=${g=>{this.client=s;let v=l.filter(k=>k!==u.slug);this.scope={...this.scope,apps:g.target.checked?[...v,u.slug]:v}}}
      />
      <span>${u.name?a`<bdi>${u.name}</bdi> <small>${u.slug}</small>`:u.slug}</span>
    </label>`,h=Object.values(this.scope).some(u=>Array.isArray(u)?u.length>0:u),m=u=>a`<label class="field">
      ${r(`session.label.${u}`,{max:e.maxima[u]})}
      <input
        type="number"
        required
        min=${u==="minutes"||u==="writes"?"1":"0"}
        max=${e.maxima[u]}
        .value=${String(i[u])}
        @input=${g=>this.numbers={...i,[u]:Math.trunc(g.target.valueAsNumber||0)}}
      />
    </label>`;return a`<p>${r("session.about")}</p>
      <form @submit=${u=>this.open(u,s,i)}>
        <label class="field">
          ${r("common.label.application")}
          <select @change=${u=>this.client=u.target.value}>
            ${s===""?a`<option value="" selected>${r("session.choose")}</option>`:o}
            ${e.clients.map(u=>a`<option value=${u.id} ?selected=${u.id===s}>${_(u.id,u.name)}</option>`)}
          </select>
        </label>
        ${d("registries")} ${d("dashboards")} ${d("acting")}
        ${this.scope.acting?a`<div class="within">${d("existing")}</div>`:o}
        ${d("backup")} ${d("control")}
        <details @toggle=${u=>{u.target.open&&this.loadApps()}}>
          <summary>${w("session.scope.apps",l.length)}</summary>
          <small>${r("session.scope.apps.about")}</small>
          ${this.appsFailure?p("error",this.appsFailure):o}
          ${this.apps?.length===0?a`<p class="note">${r("session.no_apps")}</p>`:this.apps?.map(c)}
        </details>
        <div class="row">
          ${m("minutes")} ${m("writes")} ${this.scope.acting?m("automations"):o} ${this.scope.existing?m("existing"):o}
        </div>
        <p class="note">${r("session.still_asks")}</p>
        <button class="accent" type="submit" ?disabled=${this.busy||this.hold.on||s===""||!h}>${r("session.button.open")}</button>
      </form>`}renderOpen(e){return a`<dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${Ee(e)}</dd>
        <dt>${r("session.label.scope")}</dt>
        <dd>${Se(e.scope)}</dd>
        <dt>${r("session.label.opened")}</dt>
        <dd title=${S(e.opened)}>${x(e.opened)}</dd>
        <dt>${r("session.label.until")}</dt>
        <dd title=${S(e.until)}>${x(e.until)}<br /><small>${w("session.idle",Math.ceil(e.idle_left_seconds/60))}</small></dd>
        <dt>${r("session.label.used")}</dt>
        <dd>${r("session.used_of",{used:e.used.writes,writes:e.numbers.writes})}${this.renderUsed(e.scope,e.used,e.numbers)}</dd>
      </dl>
      <p><button class="danger" ?disabled=${this.busy||this.hold.on} @click=${()=>{this.press(async()=>(await xe("end",e.id),""))}}>${r("session.button.end")}</button></p>
      <p class="note">${r("session.changes")}</p>
      <airlock-changes .session=${e.id} .revision=${this.revision+this.reads}></airlock-changes>`}renderUsed(e,t,s){return a`${e.acting?a`<br /><small>${r("session.used.automations",{used:t.automations,max:s.automations})}</small>`:o}
    ${e.existing?a`<br /><small>${r("session.used.existing",{used:t.existing,max:s.existing})}</small>`:o}`}renderReview(e){return a`<p>${r("session.review.about")}</p>
      <dl>
        <dt>${r("common.label.application")}</dt>
        <dd>${Ee(e)}</dd>
        <dt>${r("session.label.scope")}</dt>
        <dd>${Se(e.scope)}</dd>
        <dt>${r("session.label.opened")}</dt>
        <dd title=${S(e.opened)}>${x(e.opened)}</dd>
        <dt>${r("session.label.ended")}</dt>
        <dd title=${S(e.ended)}>${x(e.ended)}<br /><small>${gr(e.reason)}</small></dd>
        ${e.used===void 0?o:a`<dt>${r("session.label.used")}</dt>
              <dd>${e.used.writes}</dd>`}
        ${e.used?.refused?a`<dt>${r("session.label.refused")}</dt>
              <dd>${e.used.refused}</dd>`:o}
      </dl>
      <airlock-changes .session=${e.id} .revision=${this.revision}></airlock-changes>
      ${this.confirm?p("warning",r("session.undo_confirm")):o}
      <div class="row">
        <button class="accent" ?disabled=${this.busy||this.hold.on} @click=${()=>{this.press(async()=>(await xe("acknowledge",e.id),r("session.acknowledged")))}}>
          ${r("session.button.acknowledge")}
        </button>
        <button class="danger" ?disabled=${this.busy||this.hold.on&&!this.confirm} @click=${()=>this.undoAll(e.id)}>
          ${this.busy?r("session.button.busy"):this.confirm?r("session.button.undo_confirm"):r("session.button.undo")}
        </button>
        ${this.confirm?a`<button class="plain" @click=${()=>this.confirm=!1}>${r("common.cancel")}</button>`:o}
      </div>`}};customElements.define("airlock-session",Yt);var Fr={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function xs(n){let e={};if(typeof n=="object"&&n!==null){let t=n,s=Array.isArray(t.required)?t.required.filter(i=>typeof i=="string"):[];for(let i of s){let l=t.properties?.[i]?.type;e[i]=typeof l=="string"&&l in Fr?Fr[l]:null}}return JSON.stringify(e,null,2)}var Xt=class extends b{static properties={active:{attribute:!1},rulesHash:{attribute:!1},clients:{state:!0},tools:{state:!0},client:{state:!0},profile:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;asked="";constructor(){super(),this.active=!1,this.rulesHash=void 0,this.clients=void 0,this.tools=void 0,this.client="",this.profile="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[$,Qe,f`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}updated(e){pe(this,e)&&this.again()}async again(){let e=(this.answer!==void 0||this.loading)&&this.asked===this.question();this.drop(),await this.load(),e&&this.asked===this.question()&&await this.ask()}question(){return JSON.stringify([this.client,this.profile,this.tool,this.args])}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,s]=await Promise.all([Ue(),Un()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=s.tools??[],this.clients.some(l=>l.id===this.client&&l.profile===this.profile)||(this.client=this.clients[0]?.id??"",this.profile=this.clients[0]?.profile??"");let i=this.tools[0];i!==void 0&&!this.tools.some(l=>l.name===this.tool)&&this.selectTool(i),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}drop(){this.request++,this.answer=void 0,this.loading=!1}selectTool(e){this.tool=e.name,this.args=xs(e.input_schema),this.drop()}onClient(e){let t=this.clients?.[Number(e.target.value)];this.client=t?.id??"",this.profile=t?.profile??"",this.drop()}onTool(e){let t=e.target.value,s=this.tools?.find(i=>i.name===t);s!==void 0&&this.selectTool(s)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault(),await this.ask()}async ask(){let e=++this.request;this.answer=void 0;try{JSON.parse(this.args)}catch{this.error=r("what_if.not_json");return}this.loading=!0,this.asked=this.question();try{let t=await In(this.client,this.profile,this.tool,this.args);if(e!==this.request)return;this.answer=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?p("error",this.error):o:this.clients.length===0?a`<p>${r("what_if.no_client")}</p>`:a`
      <p>${r("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${r("common.label.application")}
            <select @change=${this.onClient}>
              ${this.clients.map((e,t)=>a`<option value=${t} ?selected=${e.id===this.client&&e.profile===this.profile}>
                    ${_(e.id,e.name)}, ${e.profile}
                  </option>`)}
            </select>
          </label>
          <label
            >${r("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(e=>a`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >${r("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="accent" type="submit">${r("what_if.button.foresee")}</button>
      </form>
      ${this.error?p("error",this.error):o}
      ${this.loading?a`<p>${r("what_if.asking")}</p>`:o} ${this.answer?this.renderAnswer(this.answer):o}
    `}renderAnswer(e){let t;return e.refusal?t=r("what_if.outcome.refused"):e.filtered?t=r("what_if.outcome.filtered"):e.in_session?t=r("what_if.outcome.in_session"):e.needs_approval?t=r("what_if.outcome.approval"):t=r("what_if.outcome.runs"),a`<dl>
      ${e.halted?a`<dt>${r("what_if.label.kill_switch")}</dt>
            <dd class="halted">${r("what_if.halted")}</dd>`:o}
      <dt>${r("what_if.label.decision")}</dt>
      <dd>${ue(e)}</dd>
      <dt>${r("what_if.label.outcome")}</dt>
      <dd>${t}</dd>
      ${e.refusal?a`<dt>${r("what_if.label.record")}</dt>
            <dd><code>${e.refusal}</code></dd>`:o}
      ${e.object?a`<dt>${r("what_if.label.changes")}</dt>
            <dd><code>${e.object}</code></dd>`:o}
      <dt>${r("common.label.tool")}</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class?H(e.tool.class):"—"})</dd>
      <dt>${r("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${r("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",Xt);var en=["overview","approvals","activity","rules","access","applications","settings"],Wr={activity:["audit","changes","written"],access:["in-force","what-if"]};function As(){let[n]=he(),[e="",t=""]=n.split("/"),s=en.includes(e)?e:"overview",i=Wr[s],l=i===void 0?"":i.includes(t)?t:i[0]??"";return{area:s,tab:l}}var Ss=["notice.audit_size","notice.disk_free"];function Es(n){return Ss.includes(n.key)?a`${xt(n)} <a href="#/activity/audit">${r("app.notice.room_link")}</a>`:xt(n)}var Rs=1e4,Ts=3e4,tn=class extends b{static properties={status:{state:!0},error:{state:!0},sessionError:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0},language:{state:!0},appearance:{state:!0},languageFailure:{state:!0},revision:{state:!0},flagged:{state:!0},waiting:{state:!0},draft:{state:!0},session:{state:!0},area:{state:!0},tab:{state:!0}};visited=new Set;statusReads=0;sessionReads=0;shownAbove="";timer;hold=new A(this);disarm;onHash=()=>this.follow();constructor(){super(),this.status=void 0,this.error="",this.sessionError="",this.failure="",this.confirm=!1,this.busy=!1,this.language=void 0,this.appearance=void 0,this.languageFailure="",this.revision=0,this.flagged=0,this.waiting=0,this.draft=!1,this.session=void 0,this.area="overview",this.tab=""}static styles=[$,f`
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
      .stale {
        color: var(--secondary-text-color);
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
    `];connectedCallback(){super.connectedCallback(),window.addEventListener("hashchange",this.onHash),this.follow(),this.poll(),this.loadLanguage(),this.loadFlagged(),this.timer=window.setInterval(()=>{this.poll()},Rs)}async poll(){await Promise.all([this.load(),this.loadWaiting(),this.loadSession()])}updated(){let e=this.above();e!==this.shownAbove&&(this.shownAbove=e,Je())}above(){let e=this.status;return JSON.stringify([this.error,this.sessionError,this.failure,this.session?.open?.id,this.session?.review?.id,this.area==="approvals",e?.restored?.record,e?.notices.map(t=>t.key),this.flagged>0])}disconnectedCallback(){super.disconnectedCallback(),window.removeEventListener("hashchange",this.onHash),window.clearInterval(this.timer),this.timer=void 0,window.clearTimeout(this.disarm)}follow(){let{area:e,tab:t}=As(),[s,i]=he(),l=t===""?e:`${e}/${t}`;s!==l&&history.replaceState(null,"",`#/${l}${i?`?${i}`:""}`),this.area=e,this.tab=t,this.visited.add(e),t!==""&&this.visited.add(`${e}/${t}`)}async loadLanguage(){try{let e=await qn();this.language=e.language,this.appearance=e.appearance,this.languageFailure=""}catch(e){this.languageFailure=e instanceof Error?e.message:String(e)}}async setLanguage(e){try{await St({language:e.value}),location.reload()}catch(t){e.value=this.language??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async setAppearance(e){try{let t=await St({appearance:e.value});this.appearance=t.appearance,t.appearance===""?delete document.documentElement.dataset.appearance:document.documentElement.dataset.appearance=t.appearance,this.languageFailure=""}catch(t){e.value=this.appearance??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async load(){let e=++this.statusReads;try{let t=await Tn();if(e!==this.statusReads)return;let s=this.status?.rules_hash;this.status=t,this.error="",s!==void 0&&s!==t.rules_hash&&this.loadFlagged()}catch(t){e===this.statusReads&&(this.error=t instanceof Error?t.message:String(t))}}async loadWaiting(){try{this.waiting=((await ie()).approvals??[]).length}catch{}}async loadSession(){let e=++this.sessionReads;try{let t=await Nn();e===this.sessionReads&&(this.session=t,this.sessionError="")}catch(t){e===this.sessionReads&&(this.sessionError=t instanceof Error?t.message:String(t))}}async endSession(e){if(!this.busy){this.busy=!0;try{await xe("end",e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.loadSession()}}}renderSession(){let e=this.session?.open,t=this.sessionError?a`<strong>${r("session.bar.not_current")}</strong> `:o;return e!==void 0?p("warning",a`${t}${r("session.bar",{application:Ee(e),scope:Se(e.scope),minutes:Math.ceil(e.left_seconds/60),writes:e.numbers.writes-e.used.writes})}
          <a href="#/approvals">${r("session.bar.link")}</a>
          <button class="danger s" ?disabled=${this.busy} @click=${()=>{this.endSession(e.id)}}>${r("session.button.end")}</button>`,r("session.bar.title")):this.session?.review&&this.area!=="approvals"?p("warning",a`${t}${r("session.bar.review")} <a href="#/approvals">${r("session.bar.link")}</a>`):o}async loadFlagged(){try{this.flagged=(await se(new URLSearchParams({limit:"1"}))).flagged}catch{}}async setHalt(e){if(!(this.busy||!e&&this.hold.on)){if(window.clearTimeout(this.disarm),!e&&!this.confirm){this.confirm=!0,this.hold.start(),this.disarm=window.setTimeout(()=>this.confirm=!1,Ts);return}this.busy=!0,this.confirm=!1;try{await Pn(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await Promise.all([this.load(),this.loadSession()])}}}async acknowledgeRestore(e){if(!this.busy){this.busy=!0;try{await zn(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}renderRestored(e){let t=e.restored;return t?p("warning",a`${r(t.log_begun?"app.restored.log_begun":"app.restored.text",{time:x(t.at)})}
            <button ?disabled=${this.busy} @click=${()=>this.acknowledgeRestore(t.record)}>${r("app.restored.acknowledge")}</button>`):o}render(){return a`${this.renderHeader()}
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
            ${this.error?p("error",this.error):o}
            ${this.sessionError&&this.sessionError!==this.error?p("error",this.sessionError):o}
            ${this.renderSession()} ${this.status?this.renderNotices(this.status):o}
            ${en.map(e=>this.visited.has(e)?a`<div ?hidden=${e!==this.area}>${this.renderArea(e)}</div>`:o)}
          </section>
        </main>
      </div>`}renderHeader(){let e=this.status;return a`<header>
      <span class="name">ha-airlock</span>
      ${e?a`${this.renderState(e)}
            <span class="spacer"></span>
            <span class="switch">${this.renderSwitch(e.halted)}</span>
            ${this.failure?p("error",this.failure):o}`:o}
    </header>`}renderState(e){let t=r(e.halted?"app.state.halted":"app.state.running");return this.error?a`<span class="stale">${r("app.state.not_current",{state:t})}</span>`:a`<span class=${e.halted?"halted":"running"}>${t}</span>`}renderNav(){let e={overview:"nav.overview",approvals:"nav.approvals",activity:"nav.activity",rules:"nav.rules",access:"nav.access",applications:"nav.applications",settings:"nav.settings"},t=s=>s==="approvals"&&this.waiting>0?a`<span class="badge warn">${this.waiting}</span>`:s==="activity"&&this.flagged>0?a`<span class="badge warn" title=${r("written.flagged_count",{count:this.flagged})}>${this.flagged}</span>`:s==="rules"&&this.draft?a`<span class="badge draft">${r("nav.badge.draft")}</span>`:o;return a`<nav aria-label=${r("nav.label")}>
      ${en.map(s=>a`<a href="#/${s}" aria-current=${s===this.area?"page":"false"}>${r(e[s])}${t(s)}</a>`)}
    </nav>`}renderNotices(e){return a`${this.renderRestored(e)}${e.notices.map(t=>p("warning",Es(t)))}
    ${this.flagged>0?p("warning",a`${w("app.notice.flagged",this.flagged)}
            <a href="#/activity/written?state=flagged">${r("app.notice.flagged_link")}</a>`):o}`}tabbed(e,t,s){let i=Wr[e]??[];return a`<div class="tabs">
        ${i.map(l=>a`<a href="#/${e}/${l}" aria-current=${this.area===e&&l===this.tab?"page":"false"}
              >${r(t[l])}${e==="activity"&&l==="written"&&this.flagged>0?a` <span class="badge warn">${this.flagged}</span>`:o}</a
            >`)}
      </div>
      ${i.map(l=>this.visited.has(`${e}/${l}`)?a`<div ?hidden=${l!==this.tab}>${s(l)}</div>`:o)}`}renderArea(e){switch(e){case"overview":return a`<h2>${r("nav.overview")}</h2>
          <airlock-overview .active=${this.area==="overview"}></airlock-overview>`;case"approvals":return a`<h2>${r("app.card.approvals")}</h2>
          <airlock-card><airlock-approvals></airlock-approvals></airlock-card>
          <airlock-card class="next" header=${r("session.title")}
            ><airlock-session .state=${this.session} .revision=${this.revision}></airlock-session
          ></airlock-card>`;case"activity":return a`<h2>${r("nav.activity")}</h2>
          ${this.tabbed(e,{audit:"app.card.audit",changes:"app.card.changes",written:"app.card.written"},t=>{switch(t){case"audit":return a`<airlock-card><airlock-audit></airlock-audit></airlock-card>`;case"changes":return a`<airlock-card><airlock-changes .revision=${this.revision}></airlock-changes></airlock-card>`;default:return a`<airlock-card
                    ><airlock-opened
                      .rulesHash=${this.status?.rules_hash}
                      .pending=${this.status?.watch?.pending}
                    ></airlock-opened></airlock-card
                  ><airlock-card
                  ><airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}></airlock-written
                ></airlock-card>`}})}`;case"rules":return a`<h2>${r("nav.rules")}</h2>
          <airlock-card><airlock-rules .active=${this.area==="rules"}></airlock-rules></airlock-card>`;case"access":return a`<h2>${r("nav.access")}</h2>
          ${this.tabbed(e,{"in-force":"app.card.in_force","what-if":"app.card.what_if"},t=>t==="in-force"?a`<airlock-card><airlock-in-force .rulesHash=${this.status?.rules_hash} .active=${this.area===e&&this.tab===t}></airlock-in-force></airlock-card>`:a`<airlock-card><airlock-what-if .rulesHash=${this.status?.rules_hash} .active=${this.area===e&&this.tab===t}></airlock-what-if></airlock-card>`)}`;case"applications":return a`<h2>${r("app.card.clients")}</h2>
          <airlock-card><airlock-clients></airlock-clients></airlock-card>`;case"settings":return a`<h2>${r("nav.settings")}</h2>
          ${this.status?this.renderStatus(this.status):o}`}}renderStatus(e){return a`<airlock-card header="ha-airlock">
      <dl>
        <dt>${r("app.label.state")}</dt>
        <dd>
          ${this.renderState(e)}
        </dd>
        <dt>${r("app.label.version")}</dt>
        <dd>${e.version}</dd>
        <dt>${r("app.label.rules_checksum")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?a`<dt>${r("app.label.rules_broken")}</dt>
              <dd class="halted">${e.rules_broken}</dd>`:o}
        <dt>${r("app.label.confinement")}</dt>
        <dd>
          ${e.confinement?.enforced?a`<code>${e.confinement.label}</code>`:a`<span class="halted">${e.confinement?.label||r("app.confinement.unknown")}</span>`}
        </dd>
        <dt>${r("app.label.page")}</dt>
        <dd><code>${e.bundle_hash}</code></dd>
        <dt>${r("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
        <dt>${r("app.label.appearance")}</dt>
        <dd>${this.renderAppearance()}</dd>
      </dl>
      ${this.languageFailure?p("error",this.languageFailure):o}
    </airlock-card>`}renderLanguage(){let e=[["",r("app.language.browser")],["en",r("app.language.en")],["de",r("app.language.de")]];return a`<select
        aria-label=${r("app.label.language")}
        ?disabled=${this.language===void 0}
        @change=${t=>{this.setLanguage(t.target)}}
      >
        ${e.map(([t,s])=>a`<option value=${t} ?selected=${this.language===t}>${s}</option>`)}
      </select>`}renderAppearance(){let e=[["",r("app.appearance.browser")],["light",r("app.appearance.light")],["dark",r("app.appearance.dark")]];return a`<select
      aria-label=${r("app.label.appearance")}
      ?disabled=${this.appearance===void 0}
      @change=${t=>{this.setAppearance(t.target)}}
    >
      ${e.map(([t,s])=>a`<option value=${t} ?selected=${this.appearance===t}>${s}</option>`)}
    </select>`}renderSwitch(e){return e?a`<button class=${this.confirm?"danger":""} ?disabled=${this.busy} aria-disabled=${this.hold.on} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?r("app.button.release_confirm"):r("app.button.release")}
      </button>
      ${this.confirm?a`<button class="plain" @click=${()=>this.confirm=!1}>${r("common.cancel")}</button>`:o}`:a`<button class="danger" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        ${r("app.button.halt")}
      </button>`}};customElements.define("airlock-app",tn);var Ls=f`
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
`,Cs=f`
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
`,Ur=f`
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
`,zs=f`
  --airlock-accent-fill: var(--ha-color-primary-30);
  --airlock-accent-fill-hover: var(--ha-color-primary-20);
`,Ps=f`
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
`,Ir=f`
  html {
    color-scheme: light;
    ${Ls}
    ${Ps}
    ${Cs}
    ${zs}
  }
  html[data-appearance="dark"] {
    color-scheme: dark;
    ${Ur}
  }
  @media (prefers-color-scheme: dark) {
    html:not([data-appearance="light"]) {
      color-scheme: dark;
      ${Ur}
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
`;var Br=Ir.styleSheet;Br&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Br]);document.body.append(document.createElement("airlock-app"));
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

lit-html/directives/keyed.js:
  (**
   * @license
   * Copyright 2021 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)
*/
