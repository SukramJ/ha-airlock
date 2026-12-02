var ge=globalThis,fe=ge.ShadowRoot&&(ge.ShadyCSS===void 0||ge.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,Fe=Symbol(),xt=new WeakMap,ee=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==Fe)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(fe&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=xt.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&xt.set(t,e))}return e}toString(){return this.cssText}},At=n=>new ee(typeof n=="string"?n:n+"",void 0,Fe),p=(n,...e)=>{let t=n.length===1?n[0]:e.reduce((r,i,o)=>r+(c=>{if(c._$cssResult$===!0)return c.cssText;if(typeof c=="number")return c;throw Error("Value passed to 'css' function must be a 'css' function result: "+c+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+n[o+1],n[0]);return new ee(t,n,Fe)},St=(n,e)=>{if(fe)n.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),i=ge.litNonce;i!==void 0&&r.setAttribute("nonce",i),r.textContent=t.cssText,n.appendChild(r)}},We=fe?n=>n:n=>n instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return At(t)})(n):n;var{is:Br,defineProperty:Vr,getOwnPropertyDescriptor:Kr,getOwnPropertyNames:Zr,getOwnPropertySymbols:Gr,getPrototypeOf:Qr}=Object,me=globalThis,Et=me.trustedTypes,Xr=Et?Et.emptyScript:"",Yr=me.reactiveElementPolyfillSupport,te=(n,e)=>n,qe={toAttribute(n,e){switch(e){case Boolean:n=n?Xr:null;break;case Object:case Array:n=n==null?n:JSON.stringify(n)}return n},fromAttribute(n,e){let t=n;switch(e){case Boolean:t=n!==null;break;case Number:t=n===null?null:Number(n);break;case Object:case Array:try{t=JSON.parse(n)}catch{t=null}}return t}},Ct=(n,e)=>!Br(n,e),Rt={attribute:!0,type:String,converter:qe,reflect:!1,useDefault:!1,hasChanged:Ct};Symbol.metadata??=Symbol("metadata"),me.litPropertyMetadata??=new WeakMap;var L=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Rt){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),i=this.getPropertyDescriptor(e,r,t);i!==void 0&&Vr(this.prototype,e,i)}}static getPropertyDescriptor(e,t,r){let{get:i,set:o}=Kr(this.prototype,e)??{get(){return this[t]},set(c){this[t]=c}};return{get:i,set(c){let d=i?.call(this);o?.call(this,c),this.requestUpdate(e,d,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Rt}static _$Ei(){if(this.hasOwnProperty(te("elementProperties")))return;let e=Qr(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(te("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(te("properties"))){let t=this.properties,r=[...Zr(t),...Gr(t)];for(let i of r)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,i]of t)this.elementProperties.set(r,i)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let i=this._$Eu(t,r);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let i of r)t.unshift(We(i))}else e!==void 0&&t.push(We(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return St(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,r);if(i!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:qe).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(i):this.setAttribute(i,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,i=r._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let o=r.getPropertyOptions(i),c=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:qe;this._$Em=i;let d=c.fromAttribute(t,o.type);this[i]=d??this._$Ej?.get(i)??d,this._$Em=null}}requestUpdate(e,t,r,i=!1,o){if(e!==void 0){let c=this.constructor;if(i===!1&&(o=this[e]),r??=c.getPropertyOptions(e),!((r.hasChanged??Ct)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(c._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:i,wrapped:o},c){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,c??t??this[e]),o!==!0||c!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,o]of this._$Ep)this[i]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[i,o]of r){let{wrapped:c}=o,d=this[i];c!==!0||this._$AL.has(i)||d===void 0||this.C(i,void 0,o,d)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};L.elementStyles=[],L.shadowRootOptions={mode:"open"},L[te("elementProperties")]=new Map,L[te("finalized")]=new Map,Yr?.({ReactiveElement:L}),(me.reactiveElementVersions??=[]).push("2.1.2");var Ue=globalThis,Tt=n=>n,ve=Ue.trustedTypes,Lt=ve?ve.createPolicy("lit-html",{createHTML:n=>n}):void 0,Je="$lit$",P=`lit$${Math.random().toFixed(9).slice(2)}$`,Be="?"+P,en=`<${Be}>`,W=document,ne=()=>W.createComment(""),se=n=>n===null||typeof n!="object"&&typeof n!="function",Ve=Array.isArray,Ht=n=>Ve(n)||typeof n?.[Symbol.iterator]=="function",Ie=`[ 	
\f\r]`,re=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Pt=/-->/g,zt=/>/g,M=RegExp(`>|${Ie}(?:([^\\s"'>=/]+)(${Ie}*=${Ie}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Nt=/'/g,Dt=/"/g,Ot=/^(?:script|style|textarea|title)$/i,Ke=n=>(e,...t)=>({_$litType$:n,strings:e,values:t}),a=Ke(1),Ln=Ke(2),Pn=Ke(3),z=Symbol.for("lit-noChange"),l=Symbol.for("lit-nothing"),jt=new WeakMap,F=W.createTreeWalker(W,129);function Mt(n,e){if(!Ve(n)||!n.hasOwnProperty("raw"))throw Error("invalid template strings array");return Lt!==void 0?Lt.createHTML(e):e}var Ft=(n,e)=>{let t=n.length-1,r=[],i,o=e===2?"<svg>":e===3?"<math>":"",c=re;for(let d=0;d<t;d++){let u=n[d],m,b,h=-1,v=0;for(;v<u.length&&(c.lastIndex=v,b=c.exec(u),b!==null);)v=c.lastIndex,c===re?b[1]==="!--"?c=Pt:b[1]!==void 0?c=zt:b[2]!==void 0?(Ot.test(b[2])&&(i=RegExp("</"+b[2],"g")),c=M):b[3]!==void 0&&(c=M):c===M?b[0]===">"?(c=i??re,h=-1):b[1]===void 0?h=-2:(h=c.lastIndex-b[2].length,m=b[1],c=b[3]===void 0?M:b[3]==='"'?Dt:Nt):c===Dt||c===Nt?c=M:c===Pt||c===zt?c=re:(c=M,i=void 0);let f=c===M&&n[d+1].startsWith("/>")?" ":"";o+=c===re?u+en:h>=0?(r.push(m),u.slice(0,h)+Je+u.slice(h)+P+f):u+P+(h===-2?d:f)}return[Mt(n,o+(n[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},ie=class n{constructor({strings:e,_$litType$:t},r){let i;this.parts=[];let o=0,c=0,d=e.length-1,u=this.parts,[m,b]=Ft(e,t);if(this.el=n.createElement(m,r),F.currentNode=this.el.content,t===2||t===3){let h=this.el.content.firstChild;h.replaceWith(...h.childNodes)}for(;(i=F.nextNode())!==null&&u.length<d;){if(i.nodeType===1){if(i.hasAttributes())for(let h of i.getAttributeNames())if(h.endsWith(Je)){let v=b[c++],f=i.getAttribute(h).split(P),w=/([.?@])?(.*)/.exec(v);u.push({type:1,index:o,name:w[2],strings:f,ctor:w[1]==="."?we:w[1]==="?"?ye:w[1]==="@"?$e:I}),i.removeAttribute(h)}else h.startsWith(P)&&(u.push({type:6,index:o}),i.removeAttribute(h));if(Ot.test(i.tagName)){let h=i.textContent.split(P),v=h.length-1;if(v>0){i.textContent=ve?ve.emptyScript:"";for(let f=0;f<v;f++)i.append(h[f],ne()),F.nextNode(),u.push({type:2,index:++o});i.append(h[v],ne())}}}else if(i.nodeType===8)if(i.data===Be)u.push({type:2,index:o});else{let h=-1;for(;(h=i.data.indexOf(P,h+1))!==-1;)u.push({type:7,index:o}),h+=P.length-1}o++}}static createElement(e,t){let r=W.createElement("template");return r.innerHTML=e,r}};function q(n,e,t=n,r){if(e===z)return e;let i=r!==void 0?t._$Co?.[r]:t._$Cl,o=se(e)?void 0:e._$litDirective$;return i?.constructor!==o&&(i?._$AO?.(!1),o===void 0?i=void 0:(i=new o(n),i._$AT(n,t,r)),r!==void 0?(t._$Co??=[])[r]=i:t._$Cl=i),i!==void 0&&(e=q(n,i._$AS(n,e.values),i,r)),e}var be=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,i=(e?.creationScope??W).importNode(t,!0);F.currentNode=i;let o=F.nextNode(),c=0,d=0,u=r[0];for(;u!==void 0;){if(c===u.index){let m;u.type===2?m=new B(o,o.nextSibling,this,e):u.type===1?m=new u.ctor(o,u.name,u.strings,this,e):u.type===6&&(m=new ke(o,this,e)),this._$AV.push(m),u=r[++d]}c!==u?.index&&(o=F.nextNode(),c++)}return F.currentNode=W,i}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},B=class n{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,i){this.type=2,this._$AH=l,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=q(this,e,t),se(e)?e===l||e==null||e===""?(this._$AH!==l&&this._$AR(),this._$AH=l):e!==this._$AH&&e!==z&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Ht(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==l&&se(this._$AH)?this._$AA.nextSibling.data=e:this.T(W.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,i=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=ie.createElement(Mt(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===i)this._$AH.p(t);else{let o=new be(i,this),c=o.u(this.options);o.p(t),this.T(c),this._$AH=o}}_$AC(e){let t=jt.get(e.strings);return t===void 0&&jt.set(e.strings,t=new ie(e)),t}k(e){Ve(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,i=0;for(let o of e)i===t.length?t.push(r=new n(this.O(ne()),this.O(ne()),this,this.options)):r=t[i],r._$AI(o),i++;i<t.length&&(this._$AR(r&&r._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=Tt(e).nextSibling;Tt(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},I=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,i,o){this.type=1,this._$AH=l,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=l}_$AI(e,t=this,r,i){let o=this.strings,c=!1;if(o===void 0)e=q(this,e,t,0),c=!se(e)||e!==this._$AH&&e!==z,c&&(this._$AH=e);else{let d=e,u,m;for(e=o[0],u=0;u<o.length-1;u++)m=q(this,d[r+u],t,u),m===z&&(m=this._$AH[u]),c||=!se(m)||m!==this._$AH[u],m===l?e=l:e!==l&&(e+=(m??"")+o[u+1]),this._$AH[u]=m}c&&!i&&this.j(e)}j(e){e===l?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},we=class extends I{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===l?void 0:e}},ye=class extends I{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==l)}},$e=class extends I{constructor(e,t,r,i,o){super(e,t,r,i,o),this.type=5}_$AI(e,t=this){if((e=q(this,e,t,0)??l)===z)return;let r=this._$AH,i=e===l&&r!==l||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==l&&(r===l||i);i&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},ke=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){q(this,e)}},Wt={M:Je,P,A:Be,C:1,L:Ft,R:be,D:Ht,V:q,I:B,H:I,N:ye,U:$e,B:we,F:ke},tn=Ue.litHtmlPolyfillSupport;tn?.(ie,B),(Ue.litHtmlVersions??=[]).push("3.3.3");var qt=(n,e,t)=>{let r=t?.renderBefore??e,i=r._$litPart$;if(i===void 0){let o=t?.renderBefore??null;r._$litPart$=i=new B(e.insertBefore(ne(),o),o,void 0,t??{})}return i._$AI(n),i};var Ze=globalThis,g=class extends L{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=qt(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return z}};g._$litElement$=!0,g.finalized=!0,Ze.litElementHydrateSupport?.({LitElement:g});var rn=Ze.litElementPolyfillSupport;rn?.({LitElement:g});(Ze.litElementVersions??=[]).push("4.2.2");var It={"common.cancel":"Abbrechen","common.sending":"Wird gesendet …","common.approve":"Freigeben","common.deny":"Ablehnen","common.by":"von {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Feld","common.label.application":"Anwendung","common.label.tool":"Tool","common.label.profile":"Profil","common.label.rules":"Regeln","common.label.area":"Bereich","common.label.entity":"Entität","common.label.waiting_since":"Wartet seit","common.error.status":"Der Server antwortete mit {status}.","app.card.approvals":"Wartet auf Freigabe","app.card.clients":"Anwendungen","app.card.rules":"Regeln","app.card.in_force":"Was eine Anwendung darf","app.card.what_if":"Aufruf testen","app.card.written":"In Home Assistant geschrieben","app.card.changes":"Konfigurationsänderungen","app.card.audit":"Audit-Protokoll","app.label.state":"Zustand","app.label.version":"Version","app.label.rules_broken":"Regeln defekt","app.label.rules_checksum":"Prüfsumme der Regeln","app.label.page":"Prüfsumme der Seite","app.label.language":"Sprache","app.language.browser":"Wie der Browser","app.language.en":"English","app.language.de":"Deutsch","app.state.halted":"Angehalten: Jeder Tool-Aufruf wird abgelehnt","app.state.running":"Läuft","app.button.halt":"Alle Tool-Aufrufe anhalten","app.button.release":"Fortsetzen","app.button.release_confirm":"Zum Fortsetzen erneut drücken: Tools laufen wieder","app.notice.flagged.one":"{count} Objekt, das ha-airlock geschrieben hat, ist nach den geltenden Regeln nicht mehr erlaubt. Es läuft weiter, bis du es rückgängig machst oder änderst.","app.notice.flagged.other":"{count} Objekte, die ha-airlock geschrieben hat, sind nach den geltenden Regeln nicht mehr erlaubt. Sie laufen weiter, bis du sie rückgängig machst oder änderst.","app.notice.flagged_link":"Anzeigen","nav.label":"Bereiche von ha-airlock","nav.overview":"Übersicht","nav.approvals":"Freigaben","nav.activity":"Aktivität","nav.rules":"Regeln","nav.access":"Zugriff","nav.applications":"Anwendungen","nav.settings":"Einstellungen","nav.badge.draft":"nicht angewendet","overview.waiting.one":"Aufruf wartet auf deine Freigabe","overview.waiting.other":"Aufrufe warten auf deine Freigabe","overview.flagged.one":"von {total} geschriebenen Objekten ist nicht mehr erlaubt","overview.flagged.other":"von {total} geschriebenen Objekten sind nicht mehr erlaubt","overview.calls.one":"Tool-Aufruf aufgezeichnet","overview.calls.other":"Tool-Aufrufe aufgezeichnet","overview.denied.one":"Tool-Aufruf von den Regeln abgelehnt","overview.denied.other":"Tool-Aufrufe von den Regeln abgelehnt","overview.rules.one":"Regel in Kraft","overview.rules.other":"Regeln in Kraft","overview.latest":"Neueste Einträge","overview.to_activity":"Alle Aktivitäten","list.search":"Suchen","list.loading":"Wird geladen …","list.value.none":"(keine)","list.facet.none":"Keine Werte.","list.facet.rule":"Regel","list.facet.kind":"Art","list.facet.state":"Zustand","list.filter.remove":"Diesen Filter entfernen","list.filter.clear":"Alle Filter löschen","list.saved.label":"Gespeichert:","list.saved.delete":"Gespeicherten Filter {name} löschen","list.saved.name":"Name des Filters","list.saved.store":"Speichern","list.saved.save":"Diesen Filter speichern","list.empty_filtered":"Nichts passt zum Filter.","list.empty_older":"Nichts Älteres.","list.count":"{from}–{to} von {total}","list.newer":"Neuere","list.older":"Ältere","list.page_size":"Einträge pro Seite","list.per_page":"{count} pro Seite","list.change_state.made":"ausgeführt","list.change_state.failed":"nicht ausgeführt","list.change_state.undone":"rückgängig gemacht","list.change_state.unconfirmed":"nicht bestätigt","audit.label.arguments":"Argumente","audit.label.duration":"Dauer","audit.label.diff":"Änderung","audit.label.rules_hash":"Prüfsumme der Regeln","audit.label.hash":"Prüfsumme des Eintrags","in_force.facet.effect":"Wirkung","in_force.label.class":"Zugriffsart","in_force.label.group":"Gruppieren nach","in_force.group.area":"Bereich","in_force.group.domain":"Domäne","in_force.group.none":"nicht gruppieren","in_force.group.no_area":"Ohne Bereich","cell.no_rule":"keine Regel","cell.raised":"verschärft","cell.stop":"Stopp: {stop}","audit.broken.title":"Das Audit-Protokoll ist nicht intakt.","audit.broken.detail":"{reason}. Die Einträge unten sind die vor dem Bruch.","audit.intact.one":"Das Protokoll ist vollständig und unverändert ({count} Eintrag geprüft).","audit.intact.other":"Das Protokoll ist vollständig und unverändert ({count} Einträge geprüft).","audit.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. Argumente werden wie aufgezeichnet angezeigt, nach der Schwärzung, und hier gekürzt; die Datei enthält sie vollständig.","audit.column.event":"Ereignis","audit.column.result":"Ergebnis","audit.empty":"Noch nichts aufgezeichnet.","audit.omitted":"{count} ausgelassen","audit.duration":"{ms} ms","audit.label.decision":"Entscheidung","audit.label.tool":"Tool","changes.done":"Rückgängig gemacht. Das Objekt ist wieder so wie vor der Änderung.","changes.empty":"Über ha-airlock wurde keine Konfiguration geändert.","changes.note":"Zeiten werden in der Zeitzone dieses Browsers angezeigt; beim Daraufzeigen erscheint die Zeit in UTC. „Nachher“ ist das, was Home Assistant nach der Änderung enthielt, von ha-airlock zurückgelesen. Rückgängig machen schreibt „Vorher“ zurück, und nur, wenn das Objekt noch so ist, wie „Nachher“ es zeigt; das wird beim Drücken geprüft.","changes.title.created":"{what} erstellt","changes.title.deleted":"{what} gelöscht","changes.title.changed":"{what} geändert","changes.title.created_named":"{kind} „{name}“ erstellt ({object})","changes.title.deleted_named":"{kind} „{name}“ gelöscht ({object})","changes.title.changed_named":"{kind} „{name}“ geändert ({object})","changes.title.renamed":"{kind} „{before}“ → „{after}“ geändert ({object})","changes.not_made":"— nicht ausgeführt: {reason}","changes.unconfirmed":"— geschrieben, aber nicht bestätigt: {reason}","changes.undone":"— rückgängig gemacht","changes.details":"Vorher und nachher","changes.column.before":"Vorher","changes.column.after":"Nachher","changes.button.undo":"Rückgängig machen","changes.button.undoing":"Wird rückgängig gemacht …","changes.button.undo_confirm":"Rückgängig machen bestätigen","changes.undo.deletes":"Rückgängig machen löscht in Home Assistant: {what}.","changes.undo.restores":"Rückgängig machen stellt in Home Assistant den Stand vor der Änderung wieder her: {what}.","changes.check.unchecked":"Konnte nicht mit Home Assistant abgeglichen werden; beim Drücken wird erneut geprüft.","changes.check.not_undoable":"Rückgängig machen nicht angeboten: Diese Änderung kann dieser Server nicht rückgängig machen.","changes.check.rule_label":"Rückgängig machen nicht angeboten: Das Objekt ist ein Label, das die Regeln des Besitzers nennen.","changes.check.in_use":"Rückgängig machen nicht angeboten: Das Objekt wird noch verwendet.","changes.check.gone":"Rückgängig machen nicht angeboten: Home Assistant findet das Objekt nicht mehr.","changes.check.rules_unread":"Rückgängig machen nicht angeboten: Die Regeln des Besitzers können nicht gelesen werden; kein Label wird zurückgeändert.","changes.check.changed_since":"Rückgängig machen nicht angeboten: Das Objekt wurde seitdem in Home Assistant geändert.","approvals.done.approved":"Freigegeben. Der Aufruf läuft, wenn die Anwendung ihn wiederholt.","approvals.done.denied":"Abgelehnt. Der Aufruf läuft nicht.","approvals.empty":"Kein Aufruf wartet.","approvals.label.state_now":"Zustand jetzt","approvals.label.decided_by":"Entschieden durch","approvals.use.control":"zum Schalten","approvals.use.read":"zum Lesen","approvals.state_unknown":"unbekannt","approvals.verb.creates":"Erstellt","approvals.verb.deletes":"Löscht","approvals.verb.changes":"Ändert","approvals.label.requested_by":"Angefragt von","approvals.label.arguments":"Argumente","approvals.column.now":"Jetzt","approvals.column.after":"Nachher","approvals.note.creation":"Dieses Objekt ist neu: Jeder Wert in der Tabelle wurde von der Anwendung gewählt.","approvals.note.deletion":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.update":"Die Spalte „Jetzt“ hat ha-airlock aus Home Assistant gelesen; die Spalte „Nachher“ ist das, was die Anwendung verlangt. Ändert sich das Objekt, bevor der Aufruf läuft, gilt die Freigabe nicht.","approvals.note.summary":"Die fett gedruckte Zeile hat ha-airlock aus den Argumenten geschrieben, nicht die Anwendung. Die Freigabe gilt für genau diesen Aufruf, einmal.","clients.done.approved":"Mit dem Profil {profile} freigegeben. Die Anwendung fährt von selbst fort.","clients.done.denied":"Abgelehnt. Die Anwendung wird darüber informiert.","clients.done.revoked":"Zugriff widerrufen. Die Anwendung hat sofort keinen Zugriff mehr.","clients.waiting.heading":"Wartet auf Freigabe","clients.waiting.empty":"Keine Anwendung wartet.","clients.label.identified_by":"Erkannt an","clients.label.answer_to":"Antwort geht an","clients.loopback":"— eine Adresse auf dem Computer, auf dem die Anwendung läuft. Jedes Programm auf diesem Computer kann sich als diese Anwendung ausgeben.","clients.note.approve_only":"Nur freigeben, wenn dies gerade eben selbst gestartet wurde und der Code oben derselbe ist, den der Browser anzeigt.","clients.profile.choose":"auswählen …","clients.approved.heading":"Freigegeben","clients.approved.empty":"Keine Anwendung ist freigegeben.","clients.label.approved":"Freigegeben","clients.label.last_used":"Zuletzt verwendet","clients.revoke.confirm":"Diesen Zugriff widerrufen? Die Anwendung hat sofort keinen Zugriff mehr.","clients.button.revoke":"Widerrufen","clients.button.revoke_access":"Zugriff widerrufen","rules.summary":"{name}: {classes} – {effect}, für {whom}","rules.summary.off":"{summary}, ausgeschaltet","rules.whom.client":"Anwendung {client}","rules.whom.profile":"Profil {profile}","rules.whom.every":"alle Anwendungen","rules.done.applied.one":"Angewendet: {count} Regel gilt, im Audit-Protokoll aufgezeichnet.","rules.done.applied.other":"Angewendet: {count} Regeln gelten, im Audit-Protokoll aufgezeichnet.","rules.done.accepted":"Akzeptiert: Die gespeicherten Regeln gelten wieder, und die Annahme ist aufgezeichnet.","rules.done.reset":"Zurückgesetzt: Die einzige Regel ist „{name}“, und das Zurücksetzen ist aufgezeichnet.","rules.preset.not_json":"Die Regeln als Text sind kein JSON; korrigiere sie, bevor du eine Vorlage hinzufügst.","rules.preset.no_list":"Die Regeln als Text enthalten keine Liste von Regeln; korrigiere sie, bevor du eine Vorlage hinzufügst.","rules.preset.added":"„{name}“ ist zu deinen Änderungen hinzugefügt. Prüfe sie, um zu sehen, was sich ändert, und wende sie dann an.","rules.broken.title":"Jeder Tool-Aufruf wird abgelehnt.","rules.broken.acceptable":"Unten stehen die gespeicherten Regeln, wie sie gelten würden. Nur akzeptieren, wenn bekannt ist, wer sie geändert hat und warum.","rules.button.accept":"Diese Regeln akzeptieren","rules.button.accept_confirm":"Zum Akzeptieren erneut drücken: Diese Regeln entscheiden jeden Aufruf","rules.broken.unusable":"Die gespeicherte Datei ist nicht verwendbar und kann daher nicht akzeptiert werden. Sie lautet:","rules.button.reset":"Auf „{name}“ zurücksetzen","rules.button.reset_confirm":"Zum Zurücksetzen erneut drücken: Nur „{name}“ bleibt","rules.in_force.one":"{count} Regel gilt. Sie entscheidet jeden Tool-Aufruf; ein Aufruf, auf den sie nicht zutrifft, wird abgelehnt, und eine Liste lässt weg, was sie nicht erlaubt. Eine Konfigurationsänderung wartet immer auf Freigabe.","rules.in_force.other":"{count} Regeln gelten. Sie entscheiden jeden Tool-Aufruf, mit der strengsten zutreffenden Wirkung; ein Aufruf, auf den keine Regel zutrifft, wird abgelehnt, und eine Liste lässt weg, was keine Regel erlaubt. Eine Konfigurationsänderung wartet immer auf Freigabe.","rules.label.draft":"Regeln als Text (JSON)","rules.button.check":"Prüfen","rules.button.apply":"Anwenden","rules.button.apply_confirm":"Zum Anwenden erneut drücken: Dies lockert die Regeln","rules.button.discard":"Änderungen verwerfen","rules.button.reread":"Regeln neu lesen","rules.note.apply":"Anwenden wird angeboten, sobald die Änderungen geprüft sind, und nur für das Geprüfte. Prüfsumme der geltenden Regeln:","rules.invalid":"Die Änderungen können nicht angewendet werden: {error}","rules.checked.heading":"Was sich durch Anwenden ändert","rules.checked.edited":"Die Regeln wurden nach der Prüfung bearbeitet. Prüfe sie erneut.","rules.checked.stale":"Die geltenden Regeln haben sich geändert, seit diese Seite sie gelesen hat. Verwirf deine Änderungen oder kopiere sie, und gehe von den geltenden Regeln aus.","rules.checked.loosens":"Diese Änderungen lockern die Regeln: Sie lassen Aufrufe laufen, die jetzt abgelehnt werden oder warten.","rules.checked.none":"Keine Regel ändert sich.","rules.checked.added":"Hinzugefügt:","rules.checked.removed":"Entfernt:","rules.checked.changed":"Geändert:","rules.checked.line_loosens":"— lockert","rules.effects.unread":"Was sie für jede Entität ändern, konnte nicht gelesen werden: Home Assistant war nicht lesbar: {reason}. Die Regeln oben werden trotzdem verglichen.","rules.effects.none":"Für die freigegebenen Anwendungen wird keine Entität anders entschieden.","rules.effects.some":"Für die freigegebenen Anwendungen werden diese Entitäten anders entschieden:","rules.effects.column.class":"Zugriffsart","rules.effects.column.from":"Von","rules.effects.column.to":"Zu","rules.effects.column.entities":"Entitäten","rules.effects.more":"{count}: {examples} und {more} weitere","rules.effects.note":"Tools, die keine Entität nennen, werden nur anhand der Regeln oben verglichen.","rules.written.some":"Was ha-airlock geschrieben hat und diese Änderungen anders entscheiden:","rules.written.none":"Nichts, was ha-airlock geschrieben hat, wird durch diese Änderungen anders entschieden.","rules.written.unread":"Was ha-airlock geschrieben hat, konnte unter diesen Änderungen nicht entschieden werden: Home Assistant war nicht lesbar: {reason}. Ob sie es anders entscheiden, ist nicht bekannt.","rules.written.state.allowed":"erlaubt","rules.written.state.flagged":"nicht mehr erlaubt","rules.written.state.undecided":"nicht entschieden","rules.written.undecided":"konnte nicht entschieden werden: {reason}","rules.written.rules":"Regeln: {rules}","rules.presets.heading":"Vorlagen","rules.presets.note":"Eine Vorlage wird zu deinen Änderungen hinzugefügt; prüfe und wende sie an, damit sie gilt.","rules.presets.add":"Hinzufügen","rules.mode.label":"Wie die Regeln bearbeitet werden","rules.mode.form":"Formular","rules.mode.text":"Text","rules.button.new":"Neue Regel","rules.bar.label":"Nicht angewendete Änderungen","rules.bar.draft":"nicht angewendet","rules.bar.none":"Keine offenen Änderungen.","rules.bar.text_only":"Die Regeln als Text sind kein Regelsatz, den das Formular lesen kann; prüfe sie, um zu sehen, warum.","rules.bar.summary.one":"{count} Regel neu oder geändert, {removed} entfernt","rules.bar.summary.other":"{count} Regeln neu oder geändert, {removed} entfernt","rules.filter.search":"Suchen: Name, ID, Bereich, Label …","rules.filter.effect":"Wirkung","rules.filter.effect_all":"Jede Wirkung","rules.filter.class":"Zugriffsart","rules.filter.class_all":"Jede Zugriffsart","rules.filter.changed":"Nur, was nicht angewendet ist","rules.filter.count.one":"{shown} von {count} Regel","rules.filter.count.other":"{shown} von {count} Regeln","rules.column.on":"An","rules.column.rule":"Regel","rules.column.selects":"Gilt für","rules.column.classes":"Zugriffsarten","rules.column.effect":"Wirkung","rules.column.except":"außer {except}","rules.mark.added":"neu","rules.mark.changed":"geändert","rules.form.none":"Wähle eine Regel in der Tabelle oder lege eine neue an.","rules.form.malformed":"Diese Regel lässt sich im Formular nicht bearbeiten: {fields} haben nicht die Form einer Regel. Bearbeite sie als Text; die Prüfung sagt, was falsch ist.","rules.form.unreadable":"Das Formular kann die Regeln nicht lesen ({error}); bearbeite sie als Text.","rules.form.new_name":"Neue Regel","rules.form.name":"Name","rules.form.id":"ID:","rules.form.enabled":"Eingeschaltet","rules.form.whom":"Für","rules.form.whom.every":"Alle Anwendungen","rules.form.whom.profile":"Ein Profil","rules.form.whom.client":"Eine Anwendung","rules.form.subject":"Gilt für (eine Bedingung genügt)","rules.form.except":"Ausgenommen","rules.form.all":"alles","rules.form.add_condition":"+ Bedingung","rules.form.add_exception":"+ Ausnahme","rules.form.classes":"Zugriffsarten","rules.form.effect":"Wirkung","rules.form.effect_refused":"* Eine gewählte Zugriffsart nimmt diese Wirkung nicht; die Prüfung lehnt die Änderungen ab.","rules.form.remove_rule":"Regel löschen","rules.form.remove_confirm":"Zum Löschen erneut drücken – gilt erst nach „Anwenden“","rules.form.search":"Nach Name oder ID suchen; Enter übernimmt eine ID wie getippt","rules.form.count.one":"{count} Entität","rules.form.count.other":"{count} Entitäten","rules.form.unknown":"Home Assistant unbekannt","rules.form.remove":"{id} entfernen","rules.form.list.entities":"Entitäten","rules.form.list.domains":"Domänen","rules.form.list.devices":"Geräte","rules.form.list.areas":"Bereiche","rules.form.list.floors":"Etagen","rules.form.list.labels":"Labels","rules.form.list.device_classes":"Geräteklassen","rules.form.list.integrations":"Integrationen","rules.form.list.entity_categories":"Entitätskategorien","in_force.no_client":"Noch ist keine Anwendung freigegeben, daher gelten für keine Regeln.","in_force.label.domain":"Domäne","in_force.loading":"Wird geladen …","in_force.label.list_tools":"Listen-Tools","in_force.no_entity":"Keine Entität trifft zu.","in_force.label.in_registry":"Registriert","in_force.yes":"ja","in_force.no":"nein","in_force.label.devices":"Geräte","in_force.label.floor":"Etage","in_force.label.labels":"Labels","in_force.label.device_class":"Geräteklasse","in_force.label.integration":"Integration","in_force.label.entity_category":"Entitätskategorie","in_force.no_rule":"Keine Regel trifft zu.","what_if.no_client":"Noch ist keine Anwendung freigegeben, daher lässt sich kein Aufruf testen.","what_if.intro":"Was ha-airlock mit einem Aufruf tun würde, nach den geltenden Regeln und Home Assistant, wie es jetzt ist. Nichts läuft, nichts wird angefragt und nichts wird aufgezeichnet.","what_if.label.arguments":"Argumente (JSON)","what_if.button.foresee":"Testen","what_if.not_json":"Die Argumente sind kein JSON.","what_if.asking":"Wird abgefragt …","what_if.outcome.refused":"Abgelehnt, bevor er läuft.","what_if.outcome.filtered":"Läuft; danach entscheidet der Filter jedes Element, die Regeln oben sagen also nur, dass die Liste läuft.","what_if.outcome.approval":"Wartet auf deine Freigabe auf dieser Seite.","what_if.outcome.runs":"Läuft.","what_if.label.kill_switch":"Angehalten","what_if.halted":"Ja: Der Aufruf wird allein deshalb abgelehnt. Unten steht, worauf er trifft, sobald Tool-Aufrufe wieder laufen.","what_if.label.decision":"Entscheidung","what_if.label.outcome":"Ergebnis","what_if.label.record":"Eintrag","what_if.label.changes":"Ändert","common.error.detail":"{message} Ursache: {detail}","error.request.too_large":"Die Anfrage ist zu groß.","error.request.shape":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.request.not_json":"Die Anfrage muss JSON sein.","error.request.not_administrator":"Nur ein Administrator von Home Assistant kann ha-airlock verwalten.","error.request.page_out_of_date":"Die Seite ist veraltet. Öffne ha-airlock erneut.","error.answer_not_encoded":"Die Antwort konnte nicht kodiert werden.","error.home_assistant_unread":"Home Assistant konnte nicht gelesen werden.","error.audit.record_number":"Das ist keine Eintragsnummer.","error.audit.unread":"Das Audit-Protokoll konnte nicht gelesen werden.","error.page.limit":"Das ist keine Anzahl von Einträgen je Seite.","error.changes.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.changes.cursor":"Diese Änderung gibt es nicht (mehr).","error.list.cursor":"Die Liste enthält den Eintrag nicht mehr, nach dem diese Seite begann.","error.changes.unknown":"Diese Änderung gibt es nicht (mehr).","error.changes.undone":"Nicht rückgängig gemacht: Die Änderung wurde bereits rückgängig gemacht.","error.changes.not_made":"Nicht rückgängig gemacht: Die Änderung wurde nicht ausgeführt; es gibt nichts rückgängig zu machen.","error.changes.not_undoable":"Nicht rückgängig gemacht: Diese Änderung kann dieser Server nicht rückgängig machen.","error.changes.changed_since":"Nicht rückgängig gemacht: Das Objekt hat sich seitdem geändert.","error.changes.rule_label":"Nicht rückgängig gemacht: Das Objekt ist ein Label, das die Regeln des Besitzers nennen; ha-airlock ändert es nicht.","error.changes.unchecked":"Nicht rückgängig gemacht: Das Objekt konnte nicht aus Home Assistant gelesen werden.","error.changes.in_use":"Nicht rückgängig gemacht: Das Objekt wird noch verwendet.","error.changes.gone":"Nicht rückgängig gemacht: Home Assistant findet das Objekt nicht mehr.","error.changes.rules_unread":"Nicht rückgängig gemacht: Die Regeln des Besitzers können nicht gelesen werden; kein Label wird zurückgeändert.","error.changes.failed":"Das Rückgängigmachen meldete ein Problem.","error.decision_unrecorded":"Die Entscheidung konnte nicht aufgezeichnet werden und ist nicht wirksam geworden.","error.approvals.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.approvals.gone":"Dieser Aufruf ist abgelaufen oder wurde bereits entschieden.","error.clients.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.clients.profile":"Wähle das Profil, mit dem die Anwendung freigegeben wird.","error.clients.gone":"Diese Anfrage ist abgelaufen oder wurde bereits entschieden.","error.clients.grant_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.clients.grant_gone":"Diese Anwendung ist nicht mehr freigegeben.","error.clients.revoke_unsaved":"Der Zugriff ist jetzt beendet, aber die Änderung konnte nicht gespeichert werden. Startet ha-airlock neu, bevor es seine Freigaben das nächste Mal speichert, kann die Anwendung ihren Zugriff zurückerhalten: Prüfe das Protokoll der App und sieh dir diese Liste nach einem Neustart an.","error.in_force.client_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.client_unknown":"Keine freigegebene Anwendung hat diese ID.","error.in_force.client_profiles":"Die Anwendung hat Freigaben mit verschiedenen Profilen; widerrufe alle bis auf eine.","error.in_force.entity_shape":"Das ist keine Entitäts-ID.","error.in_force.entity_unknown":"Home Assistant kennt diese Entität nicht.","error.names.kind":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.class":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.in_force.group":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.rules.not_in_force":"ha-airlock lehnt jeden Aufruf ab: Seine Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.too_long":"Die Regeln sind länger als {limit} Bytes.","error.rules.stale_draft":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Prüfe deine Änderungen erneut.","error.rules.stale":"Nichts geändert: Die Regeln haben sich geändert, seit sie gezeigt wurden. Sieh sie dir erneut an.","error.rules.invalid":"Nichts geändert: Die Regeln sind nicht gültig.","error.rules.not_checked":"Nichts geändert: Die Änderungen wurden nicht gegen die geltenden Regeln geprüft. Prüfe sie erneut.","error.rules.loosen":"Nichts geändert: Die Änderungen lockern die Regeln. Prüfe sie und sieh dir zuerst an, was sie öffnen.","error.rules.shown_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.rules.in_order":"Nichts geändert: Die gespeicherten Regeln sind in Ordnung.","error.rules.broken":"Nichts geändert: Die gespeicherten Regeln sind nicht die zuletzt aufgezeichneten.","error.rules.failed":"Die Regeln meldeten ein Problem.","error.halt.unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.halt.engaged_unrecorded":"Jetzt angehalten, aber das konnte nicht aufgezeichnet oder gespeichert werden: Ein Neustart kann es aufheben. Prüfe das Protokoll der App.","error.halt.release_unrecorded":"Weiter angehalten: Das Fortsetzen konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App und setze dann erneut fort.","error.halt.press_unrecorded":"Nicht angehalten, aber der Druck konnte nicht aufgezeichnet oder gespeichert werden. Prüfe das Protokoll der App.","error.preferences.language_unknown":"Wähle Englisch, Deutsch oder die Sprache des Browsers.","error.preferences.unstored":"Die Wahl konnte nicht gespeichert werden. Prüfe das Protokoll der App.","error.filters.view":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.filters.name":"Ein gespeicherter Filter braucht einen Namen mit höchstens 64 Zeichen.","error.filters.query":"Der Filter ist zu lang oder keine Abfrage einer Liste.","error.filters.too_many":"Eine Liste behält höchstens 20 gespeicherte Filter. Entferne zuerst einen.","error.filters.unknown":"Es gibt keinen gespeicherten Filter mit diesem Namen.","error.what_if.shape":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.what_if.tool_unnamed":"Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu.","error.what_if.arguments_not_object":"Die Argumente müssen ein JSON-Objekt sein.","notice.policy_file":"Die Richtliniendatei {path} wird nicht mehr gelesen: Die Regeln auf dieser Seite entscheiden, was eine Anwendung darf. Entferne die Datei, sobald deine Regeln stehen.","stop.unauthenticated":"der Aufrufer ist nicht angemeldet","stop.halted":"ha-airlock ist angehalten","stop.rate_limited":"die Anwendung hat zu viele Aufrufe gesendet","stop.rules_broken":"die Regeln sind nicht die zuletzt aufgezeichneten","stop.unknown_tool":"dieses Tool gibt es nicht","stop.undeclared_change":"das Tool erklärt nicht, was es ändert","stop.undeclared_action":"das Tool erklärt nicht, was es tut","stop.undeclared_endpoint":"das Tool wollte Home Assistant eine Anfrage senden, die es nicht erklärt","stop.undeclared_subjects":"das Tool erklärt nicht, worum es geht","stop.own_app_unknown":"die eigenen Entitäten der App lassen sich nicht unterscheiden","stop.own_app":"die Entität gehört zur App von ha-airlock selbst","stop.forwards":"die Entität wirkt beim Steuern auf andere Entitäten","stop.invalid_arguments":"die Argumente sind nicht gültig","stop.unresolved":"die Betroffenen konnten nicht gelesen werden","stop.shape_mismatch":"das Ergebnis hat nicht die erklärte Form","stop.filtered":"die Regeln haben Einträge der Liste ausgelassen","stop.too_large":"die Änderung ist zu groß, um sie dem Besitzer vorzulegen","stop.rule_label":"die Änderung betrifft ein Label, das die Regeln des Besitzers nennen, oder ein solches Label lässt sich nicht prüfen","stop.content_unchecked":"ha-airlock kann nicht lesen, was diese Konfiguration tun würde","stop.content_refused":"die Konfiguration enthält etwas, das ha-airlock nicht schreibt","stop.lock_minimum":"die Konfiguration nennt ein Schloss, eine Alarmanlage oder ein Garagen-, Tür- oder Tor-Cover","stop.unknown_entity":"die Konfiguration nennt eine Entität, die Home Assistant nicht kennt","stop.undo":"ein Rückgängigmachen","written.note":"Szenen, Skripte und Automationen, die ha-airlock geschrieben hat und die noch stehen, jeweils gegen die geltenden Regeln geprüft, wie ein erneutes Schreiben geprüft würde. „Nicht mehr erlaubt“ ändert nichts in Home Assistant: Was geschrieben wurde, läuft, bis du es rückgängig machst oder änderst.","written.empty":"ha-airlock hat keine Szene, kein Skript und keine Automation geschrieben, die noch steht.","written.title":"{kind} {what}","written.title_named":"{kind} „{name}“ ({what})","written.state.allowed":"von den geltenden Regeln erlaubt","written.state.flagged":"nicht mehr erlaubt: die geltenden Regeln würden es verweigern","written.state.undecided":"nicht entschieden","written.denied":"verweigert durch {rules}","written.no_rule":"keine Regel erlaubt es","written.at":"bei {place}","written.object_unknown":"Seine Entität ist nie bekannt geworden; sein Inhalt wurde entschieden, das Objekt selbst nicht.","written.changed_since":"In Home Assistant geändert, seit ha-airlock es geschrieben hat; ein Rückgängigmachen würde verweigert.","written.details":"Wie geschrieben und wie es jetzt ist","written.column.written":"Wie geschrieben","written.column.now":"Jetzt","written.load":"Erneut prüfen","written.changed_since_fields":"In Home Assistant geändert, seit ha-airlock es geschrieben hat (Felder: {fields}); ein Rückgängigmachen würde verweigert.","written.flagged_count":"{count} nicht mehr erlaubt","stop.client_unknown":"die Anwendung, die es geschrieben hat, ist nicht mehr zugelassen","label.named":"„{name}“","label.effect.allow":"Erlauben","label.effect.ask":"Nachfragen","label.effect.deny":"Ablehnen","label.class.read":"Lesen","label.class.control":"Steuern","label.class.diagnose":"Diagnose","label.class.configure":"{kinds} ändern","label.kind.helper":"Helfer","label.kind.area":"Bereich","label.kind.label":"Label","label.kind.entity":"Entität","label.kind.scene":"Szene","label.kind.script":"Skript","label.kind.automation":"Automation","label.kind.dashboard":"Dashboard","label.kinds.helper":"Helfer","label.kinds.area":"Bereiche","label.kinds.label":"Labels","label.kinds.entity":"Entitäten","label.kinds.scene":"Szenen","label.kinds.script":"Skripte","label.kinds.automation":"Automationen","label.kinds.dashboard":"Dashboards","label.event.tool_call":"Tool-Aufruf","label.event.client_approved":"Anwendung freigegeben","label.event.client_denied":"Anwendung abgelehnt","label.event.action_approved":"Aufruf freigegeben","label.event.action_denied":"Aufruf abgelehnt","label.event.action_expired":"Freigabe abgelaufen","label.event.kill_switch":"Anhalten","label.event.grant_revoked":"Zugriff widerrufen","label.event.rules":"Regeln","label.event.change_undone":"Änderung rückgängig gemacht","label.event.change_not_undone":"Änderung nicht rückgängig gemacht","label.event.change_undo_failed":"Rückgängig machen fehlgeschlagen","label.decision.denied":"abgelehnt","label.decision.approved":"freigegeben","label.decision.expired":"abgelaufen","label.decision.engaged":"angehalten","label.decision.released":"fortgesetzt","label.decision.filtered":"gefiltert","label.decision.undo":"rückgängig gemacht","label.decision.bootstrap":"erste Regeln","label.decision.created":"erstellt","label.decision.applied":"angewendet","label.decision.accepted":"akzeptiert","label.decision.reset":"zurückgesetzt","label.decision.profile":"Profil {profile}","preset.read-everything.name":"Alles lesen","preset.read-everything.description":"Jede Anwendung liest jede Entität und diagnostiziert das System. Wird das Lesen einer Entität abgelehnt, steht ihr Name trotzdem im freien Text einer Diagnose.","preset.control-lights-and-switches.name":"Lichter und Schalter steuern","preset.control-lights-and-switches.description":"Jede Anwendung schaltet jedes Licht und jeden Schalter, ohne nachzufragen.","preset.configure-helpers.name":"Helfer ändern","preset.configure-helpers.description":"Jede Anwendung darf eine Änderung an einem Helfer vorschlagen; jede wartet auf deine Freigabe."};var Ge={"common.cancel":"Cancel","common.sending":"Sending …","common.approve":"Approve","common.deny":"Deny","common.by":"by {name}","common.age.seconds":"{s} s","common.age.minutes":"{m} min {s} s","common.column.field":"Field","common.label.application":"Application","common.label.tool":"Tool","common.label.profile":"Profile","common.label.rules":"Rules","common.label.area":"Area","common.label.entity":"Entity","common.label.waiting_since":"Waiting since","common.error.status":"The server answered {status}.","app.card.approvals":"Waiting for your approval","app.card.clients":"Applications","app.card.rules":"Rules","app.card.in_force":"What an application may do","app.card.what_if":"Test a call","app.card.written":"Written to Home Assistant","app.card.changes":"Configuration changes","app.card.audit":"Audit log","app.label.state":"State","app.label.version":"Version","app.label.rules_broken":"Rules broken","app.label.rules_checksum":"Checksum of the rules","app.label.page":"Checksum of the page","app.label.language":"Language","app.language.browser":"As the browser","app.language.en":"English","app.language.de":"Deutsch","app.state.halted":"Halted: every tool call is refused","app.state.running":"Running","app.button.halt":"Halt all tool calls","app.button.release":"Release","app.button.release_confirm":"Press again to release: tools run again","app.notice.flagged.one":"{count} item ha-airlock wrote is no longer allowed by the rules in force. It still runs until you undo or change it.","app.notice.flagged.other":"{count} items ha-airlock wrote are no longer allowed by the rules in force. They still run until you undo or change them.","app.notice.flagged_link":"Show them","nav.label":"Areas of ha-airlock","nav.overview":"Overview","nav.approvals":"Approvals","nav.activity":"Activity","nav.rules":"Rules","nav.access":"Access","nav.applications":"Applications","nav.settings":"Settings","nav.badge.draft":"not applied","overview.waiting.one":"call waits for your approval","overview.waiting.other":"calls wait for your approval","overview.flagged.one":"of {total} written items is no longer allowed","overview.flagged.other":"of {total} written items are no longer allowed","overview.calls.one":"tool call recorded","overview.calls.other":"tool calls recorded","overview.denied.one":"tool call denied by the rules","overview.denied.other":"tool calls denied by the rules","overview.rules.one":"rule in force","overview.rules.other":"rules in force","overview.latest":"Latest records","overview.to_activity":"All activity","list.search":"Search","list.loading":"Loading …","list.value.none":"(none)","list.facet.none":"No values.","list.facet.rule":"Rule","list.facet.kind":"Kind","list.facet.state":"State","list.filter.remove":"Remove this filter","list.filter.clear":"Clear all filters","list.saved.label":"Saved:","list.saved.delete":"Delete the saved filter {name}","list.saved.name":"Name of the filter","list.saved.store":"Save","list.saved.save":"Save this filter","list.empty_filtered":"Nothing matches the filter.","list.empty_older":"Nothing older.","list.count":"{from}–{to} of {total}","list.newer":"Newer","list.older":"Older","list.page_size":"Entries per page","list.per_page":"{count} per page","list.change_state.made":"made","list.change_state.failed":"not made","list.change_state.undone":"undone","list.change_state.unconfirmed":"not confirmed","audit.label.arguments":"Arguments","audit.label.duration":"Duration","audit.label.diff":"Change","audit.label.rules_hash":"Checksum of the rules","audit.label.hash":"Checksum of the record","in_force.facet.effect":"Effect","in_force.label.class":"Type of access","in_force.label.group":"Group by","in_force.group.area":"area","in_force.group.domain":"domain","in_force.group.none":"no grouping","in_force.group.no_area":"No area","cell.no_rule":"no rule","cell.raised":"raised","cell.stop":"stop: {stop}","audit.broken.title":"The audit log is not intact.","audit.broken.detail":"{reason}. The records below are the ones before the break.","audit.intact.one":"The log is complete and unchanged ({count} record checked).","audit.intact.other":"The log is complete and unchanged ({count} records checked).","audit.note":"Times are shown in this browser's time zone; point at one to see it in UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in full.","audit.column.event":"Event","audit.column.result":"Result","audit.empty":"Nothing is recorded yet.","audit.omitted":"{count} omitted","audit.duration":"{ms} ms","audit.label.decision":"Decision","audit.label.tool":"Tool","changes.done":"Undone. The object is as it was before the change.","changes.empty":"No configuration was changed through ha-airlock.","changes.note":`Times are shown in this browser's time zone; point at one to see it in UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.`,"changes.title.created":"Created {what}","changes.title.deleted":"Deleted {what}","changes.title.changed":"Changed {what}","changes.title.created_named":'{kind} "{name}" created ({object})',"changes.title.deleted_named":'{kind} "{name}" deleted ({object})',"changes.title.changed_named":'{kind} "{name}" changed ({object})',"changes.title.renamed":'{kind} "{before}" → "{after}" changed ({object})',"changes.not_made":"— not made: {reason}","changes.unconfirmed":"— written, but not confirmed: {reason}","changes.undone":"— undone","changes.details":"Before and after","changes.column.before":"Before","changes.column.after":"After","changes.button.undo":"Undo","changes.button.undoing":"Undoing …","changes.button.undo_confirm":"Confirm undo","changes.undo.deletes":"Undo deletes this in Home Assistant: {what}.","changes.undo.restores":"Undo puts this back in Home Assistant as it was before the change: {what}.","changes.check.unchecked":"Could not be checked against Home Assistant; the undo checks again when pressed.","changes.check.not_undoable":"Not offered for undo: this server cannot take this change back.","changes.check.rule_label":"Not offered for undo: the object is a label the owner's rules name.","changes.check.in_use":"Not offered for undo: the object is still in use.","changes.check.gone":"Not offered for undo: Home Assistant does not find the object any more.","changes.check.rules_unread":"Not offered for undo: the owner's rules cannot be read, so no label is changed back.","changes.check.changed_since":"Not offered for undo: the object has changed in Home Assistant since.","approvals.done.approved":"Approved. The call runs when the application repeats it.","approvals.done.denied":"Denied. The call does not run.","approvals.empty":"No call is waiting.","approvals.label.state_now":"State now","approvals.label.decided_by":"Decided by","approvals.use.control":"to switch it","approvals.use.read":"to read it","approvals.state_unknown":"not known","approvals.verb.creates":"Creates","approvals.verb.deletes":"Deletes","approvals.verb.changes":"Changes","approvals.label.requested_by":"Requested by","approvals.label.arguments":"Arguments","approvals.column.now":"Now","approvals.column.after":"After","approvals.note.creation":"This object is new: every value in the table was chosen by the application.","approvals.note.deletion":'The column "Now" was read from Home Assistant by ha-airlock. If the object changes before the call runs, the approval does not apply.',"approvals.note.update":'The column "Now" was read from Home Assistant by ha-airlock; the column "After" is what the application asks for. If the object changes before the call runs, the approval does not apply.',"approvals.note.summary":"The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for exactly this call, once.","clients.done.approved":"Approved with the profile {profile}. The application continues on its own.","clients.done.denied":"Denied. The application is told so.","clients.done.revoked":"Access revoked. The application has no access any more.","clients.waiting.heading":"Waiting for your approval","clients.waiting.empty":"No application is waiting.","clients.label.identified_by":"Identified by","clients.label.answer_to":"Answer goes to","clients.loopback":"— an address on the computer running the application. Any program on that computer can claim to be this application.","clients.note.approve_only":"Approve only if you started this yourself just now and the code above is the one your browser shows.","clients.profile.choose":"choose …","clients.approved.heading":"Approved","clients.approved.empty":"No application is approved.","clients.label.approved":"Approved","clients.label.last_used":"Last used","clients.revoke.confirm":"Revoke this access? The application loses its access at once.","clients.button.revoke":"Revoke","clients.button.revoke_access":"Revoke access","rules.summary":"{name}: {classes} – {effect}, for {whom}","rules.summary.off":"{summary}, switched off","rules.whom.client":"application {client}","rules.whom.profile":"profile {profile}","rules.whom.every":"every application","rules.done.applied.one":"Applied: {count} rule is in force, recorded in the audit log.","rules.done.applied.other":"Applied: {count} rules are in force, recorded in the audit log.","rules.done.accepted":"Accepted: the stored rules are in force again, and your acceptance is recorded.","rules.done.reset":'Reset: the only rule is "{name}", and the reset is recorded.',"rules.preset.not_json":"The rules as text are not JSON; correct them before adding a preset.","rules.preset.no_list":"The rules as text hold no list of rules; correct them before adding a preset.","rules.preset.added":'"{name}" is added to your changes. Check them to see what they change, then apply them.',"rules.broken.title":"Every tool call is refused.","rules.broken.acceptable":"Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.","rules.button.accept":"Accept these rules","rules.button.accept_confirm":"Press again to accept: these rules decide every call","rules.broken.unusable":"The stored file cannot be used, so it cannot be accepted. It reads:","rules.button.reset":'Reset to "{name}"',"rules.button.reset_confirm":'Press again to reset: only "{name}" stays',"rules.in_force.one":"{count} rule is in force. It decides every tool call; a call it does not match is refused, and a list leaves out what it does not allow. A configuration change always waits for approval.","rules.in_force.other":"{count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits for approval.","rules.label.draft":"Rules as text (JSON)","rules.button.check":"Check","rules.button.apply":"Apply","rules.button.apply_confirm":"Press again to apply: this loosens the rules","rules.button.discard":"Discard changes","rules.button.reread":"Read the rules again","rules.note.apply":"Apply is offered once the changes are checked, and only for what was checked. Checksum of the rules in force:","rules.invalid":"The changes cannot be applied: {error}","rules.checked.heading":"What applying changes","rules.checked.edited":"The rules were edited after the check. Check them again.","rules.checked.stale":"The rules in force changed since this page read them. Discard your changes or copy them, and start from the rules in force.","rules.checked.loosens":"These changes loosen the rules: they let calls run that are refused or wait now.","rules.checked.none":"No rule changes.","rules.checked.added":"Added:","rules.checked.removed":"Removed:","rules.checked.changed":"Changed:","rules.checked.line_loosens":"— loosens","rules.effects.unread":"What they change for each entity could not be read: Home Assistant could not be read: {reason}. The rules above are compared all the same.","rules.effects.none":"For the approved applications, no entity is decided otherwise.","rules.effects.some":"For the approved applications, these entities are decided otherwise:","rules.effects.column.class":"Type of access","rules.effects.column.from":"From","rules.effects.column.to":"To","rules.effects.column.entities":"Entities","rules.effects.more":"{count}: {examples} and {more} more","rules.effects.note":"Tools that name no entity are compared by the rules above only.","rules.written.some":"What ha-airlock wrote that these changes decide otherwise:","rules.written.none":"Nothing ha-airlock wrote is decided otherwise by these changes.","rules.written.unread":"What ha-airlock wrote could not be decided under these changes: Home Assistant could not be read: {reason}. Whether they decide it otherwise is not known.","rules.written.state.allowed":"allowed","rules.written.state.flagged":"no longer allowed","rules.written.state.undecided":"not decided","rules.written.undecided":"could not be decided: {reason}","rules.written.rules":"rules: {rules}","rules.presets.heading":"Presets","rules.presets.note":"A preset is added to your changes; check and apply them to put it in force.","rules.presets.add":"Add","rules.mode.label":"How the rules are edited","rules.mode.form":"Form","rules.mode.text":"Text","rules.button.new":"New rule","rules.bar.label":"Changes not applied","rules.bar.draft":"not applied","rules.bar.none":"No pending changes.","rules.bar.text_only":"The rules as text are not a rule set the form can read; check them to see why.","rules.bar.summary.one":"{count} rule added or changed, {removed} removed","rules.bar.summary.other":"{count} rules added or changed, {removed} removed","rules.filter.search":"Search: name, id, area, label …","rules.filter.effect":"Effect","rules.filter.effect_all":"Every effect","rules.filter.class":"Type of access","rules.filter.class_all":"Every type of access","rules.filter.changed":"Only what is not applied","rules.filter.count.one":"{shown} of {count} rule","rules.filter.count.other":"{shown} of {count} rules","rules.column.on":"On","rules.column.rule":"Rule","rules.column.selects":"Applies to","rules.column.classes":"Types of access","rules.column.effect":"Effect","rules.column.except":"except {except}","rules.mark.added":"new","rules.mark.changed":"changed","rules.form.none":"Choose a rule in the table, or add a new one.","rules.form.malformed":"This rule cannot be edited in the form: {fields} do not have the shape of a rule. Edit it as text; the check says what is wrong.","rules.form.unreadable":"The form cannot read the rules ({error}); edit them as text.","rules.form.new_name":"New rule","rules.form.name":"Name","rules.form.id":"Id:","rules.form.enabled":"Switched on","rules.form.whom":"For","rules.form.whom.every":"Every application","rules.form.whom.profile":"A profile","rules.form.whom.client":"One application","rules.form.subject":"Applies to (any condition is enough)","rules.form.except":"Except","rules.form.all":"everything","rules.form.add_condition":"+ Condition","rules.form.add_exception":"+ Exception","rules.form.classes":"Types of access","rules.form.effect":"Effect","rules.form.effect_refused":"* A chosen type of access does not take this effect; the check will refuse the changes.","rules.form.remove_rule":"Delete rule","rules.form.remove_confirm":'Press again to delete – takes effect after "Apply"',"rules.form.search":"Search by name or id; Enter takes an id as typed","rules.form.count.one":"{count} entity","rules.form.count.other":"{count} entities","rules.form.unknown":"unknown to Home Assistant","rules.form.remove":"Remove {id}","rules.form.list.entities":"Entities","rules.form.list.domains":"Domains","rules.form.list.devices":"Devices","rules.form.list.areas":"Areas","rules.form.list.floors":"Floors","rules.form.list.labels":"Labels","rules.form.list.device_classes":"Device classes","rules.form.list.integrations":"Integrations","rules.form.list.entity_categories":"Entity categories","in_force.no_client":"No application is approved yet, so no rules apply to one.","in_force.label.domain":"Domain","in_force.loading":"Loading …","in_force.label.list_tools":"List tools","in_force.no_entity":"No entity matches.","in_force.label.in_registry":"In registry","in_force.yes":"yes","in_force.no":"no","in_force.label.devices":"Devices","in_force.label.floor":"Floor","in_force.label.labels":"Labels","in_force.label.device_class":"Device class","in_force.label.integration":"Integration","in_force.label.entity_category":"Entity category","in_force.no_rule":"No rule matches.","what_if.no_client":"No application is approved yet, so no call can be tested.","what_if.intro":"What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now. Nothing runs, nothing is asked for and nothing is recorded.","what_if.label.arguments":"Arguments (JSON)","what_if.button.foresee":"Test","what_if.not_json":"The arguments are not JSON.","what_if.asking":"Asking …","what_if.outcome.refused":"Refused before it runs.","what_if.outcome.filtered":"Runs; the filter then decides each item, so the rules above say only that the list runs.","what_if.outcome.approval":"Waits for your approval on this page.","what_if.outcome.runs":"Runs.","what_if.label.kill_switch":"Halted","what_if.halted":"Yes: the call is refused for that alone. Below is what it meets once tool calls run again.","what_if.label.decision":"Decision","what_if.label.outcome":"Outcome","what_if.label.record":"Record","what_if.label.changes":"Changes","common.error.detail":"{message} Cause: {detail}","error.request.too_large":"The request is too large.","error.request.shape":"The page sent an incomplete request. Reload it.","error.request.not_json":"The request must be JSON.","error.request.not_administrator":"Only a Home Assistant administrator can manage ha-airlock.","error.request.page_out_of_date":"The page is out of date. Open ha-airlock again.","error.answer_not_encoded":"The answer could not be encoded.","error.home_assistant_unread":"Home Assistant could not be read.","error.audit.record_number":"That is not a record number.","error.audit.unread":"The audit log could not be read.","error.page.limit":"That is not a number of entries per page.","error.changes.unnamed":"The page sent an incomplete request. Reload it.","error.changes.cursor":"That change does not exist (any more).","error.list.cursor":"The list no longer holds the item this page started after.","error.changes.unknown":"That change does not exist (any more).","error.changes.undone":"Not undone: the change was undone already.","error.changes.not_made":"Not undone: the change was not made; there is nothing to undo.","error.changes.not_undoable":"Not undone: this change cannot be undone by this server.","error.changes.changed_since":"Not undone: the object has changed since.","error.changes.rule_label":"Not undone: the object is a label the owner's rules name, which ha-airlock does not change.","error.changes.unchecked":"Not undone: the object could not be read from Home Assistant.","error.changes.in_use":"Not undone: the object is still in use.","error.changes.gone":"Not undone: Home Assistant does not find the object any more.","error.changes.rules_unread":"Not undone: the owner's rules cannot be read, so no label is changed back.","error.changes.failed":"The undo reported a problem.","error.decision_unrecorded":"The decision could not be recorded and did not take effect.","error.approvals.unnamed":"The page sent an incomplete request. Reload it.","error.approvals.gone":"That call has expired or was already decided.","error.clients.unnamed":"The page sent an incomplete request. Reload it.","error.clients.profile":"Choose the profile the application is approved with.","error.clients.gone":"That request has expired or was already decided.","error.clients.grant_unnamed":"The page sent an incomplete request. Reload it.","error.clients.grant_gone":"That application is not approved any more.","error.clients.revoke_unsaved":"Access ended now, but the change could not be saved. If ha-airlock restarts before it next saves its grants, the application may get its access back: check the App's log, and look at this list after a restart.","error.in_force.client_unnamed":"The page sent an incomplete request. Reload it.","error.in_force.client_unknown":"No approved application has that id.","error.in_force.client_profiles":"The application holds grants of different profiles; revoke all but one.","error.in_force.entity_shape":"That is not an entity id.","error.in_force.entity_unknown":"Home Assistant does not know that entity.","error.names.kind":"The page sent an incomplete request. Reload it.","error.in_force.class":"The page sent an incomplete request. Reload it.","error.in_force.group":"The page sent an incomplete request. Reload it.","error.rules.not_in_force":"ha-airlock refuses every call: its rules are not the ones last recorded.","error.rules.too_long":"The rules are longer than {limit} bytes.","error.rules.stale_draft":"Nothing changed: the rules changed since they were shown. Check your changes again.","error.rules.stale":"Nothing changed: the rules changed since they were shown. Look at them again.","error.rules.invalid":"Nothing changed: the rules are not valid.","error.rules.not_checked":"Nothing changed: the changes were not checked against the rules in force. Check them again.","error.rules.loosen":"Nothing changed: the changes loosen the rules. Check them and look at what they open first.","error.rules.shown_unnamed":"The page sent an incomplete request. Reload it.","error.rules.in_order":"Nothing changed: the stored rules are in order.","error.rules.broken":"Nothing changed: the stored rules are not the ones last recorded.","error.rules.failed":"The rules reported a problem.","error.halt.unnamed":"The page sent an incomplete request. Reload it.","error.halt.engaged_unrecorded":"Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.","error.halt.release_unrecorded":"Still halted: the release could not be recorded or stored. Check the App's log, then release again.","error.halt.press_unrecorded":"Not halted, but the press could not be recorded or stored. Check the App's log.","error.preferences.language_unknown":"Choose English, German or the browser's language.","error.preferences.unstored":"The choice could not be stored. Check the App's log.","error.filters.view":"The page sent an incomplete request. Reload it.","error.filters.name":"A saved filter needs a name of at most 64 characters.","error.filters.query":"The filter is too long, or not a list's query.","error.filters.too_many":"A list keeps at most 20 saved filters. Remove one first.","error.filters.unknown":"There is no saved filter of that name.","error.what_if.shape":"The page sent an incomplete request. Reload it.","error.what_if.tool_unnamed":"The page sent an incomplete request. Reload it.","error.what_if.arguments_not_object":"The arguments must be a JSON object.","notice.policy_file":"The policy file {path} is no longer read: the rules on this page decide what an application may do. Remove the file once your rules are set.","stop.unauthenticated":"the caller is not authenticated","stop.halted":"ha-airlock is halted","stop.rate_limited":"the application sent too many calls","stop.rules_broken":"the rules are not the ones last recorded","stop.unknown_tool":"there is no such tool","stop.undeclared_change":"the tool does not declare what it changes","stop.undeclared_action":"the tool does not declare what it does","stop.undeclared_endpoint":"the tool tried to send Home Assistant a request it does not declare","stop.undeclared_subjects":"the tool does not declare what it is about","stop.own_app_unknown":"the App's own entities cannot be told apart","stop.own_app":"the entity belongs to ha-airlock's own App","stop.forwards":"the entity acts on other entities when it is controlled","stop.invalid_arguments":"the arguments are not valid","stop.unresolved":"the subjects could not be read","stop.shape_mismatch":"the result does not have the declared shape","stop.filtered":"the rules left items of the list out","stop.too_large":"the change is too large to put before the owner","stop.rule_label":"the change touches a label the owner's rules name, or such a label cannot be checked","stop.content_unchecked":"ha-airlock cannot read what this configuration would do","stop.content_refused":"the configuration holds something ha-airlock does not write","stop.lock_minimum":"the configuration names a lock, an alarm panel, or a garage, door or gate cover","stop.unknown_entity":"the configuration names an entity Home Assistant does not know","stop.undo":"an undo","written.note":'Scenes, scripts and automations ha-airlock wrote that still stand, each checked against the rules in force as writing it again would be. "No longer allowed" changes nothing in Home Assistant: what was written runs until you undo or change it.',"written.empty":"ha-airlock wrote no scene, script or automation that still stands.","written.title":"{kind} {what}","written.title_named":'{kind} "{name}" ({what})',"written.state.allowed":"allowed by the rules in force","written.state.flagged":"no longer allowed: the rules in force would refuse it","written.state.undecided":"not decided","written.denied":"denied by {rules}","written.no_rule":"no rule allows it","written.at":"at {place}","written.object_unknown":"Its entity was never learned; its content was decided, the object itself was not.","written.changed_since":"Changed in Home Assistant since ha-airlock wrote it; an undo would be refused.","written.details":"As written and as it is now","written.column.written":"As written","written.column.now":"Now","written.load":"Check again","written.changed_since_fields":"Changed in Home Assistant since ha-airlock wrote it (fields: {fields}); an undo would be refused.","written.flagged_count":"{count} no longer allowed","stop.client_unknown":"the application that wrote it is no longer approved","label.named":'"{name}"',"label.effect.allow":"Allow","label.effect.ask":"Ask first","label.effect.deny":"Deny","label.class.read":"Read","label.class.control":"Control","label.class.diagnose":"Diagnose","label.class.configure":"Change {kinds}","label.kind.helper":"Helper","label.kind.area":"Area","label.kind.label":"Label","label.kind.entity":"Entity","label.kind.scene":"Scene","label.kind.script":"Script","label.kind.automation":"Automation","label.kind.dashboard":"Dashboard","label.kinds.helper":"helpers","label.kinds.area":"areas","label.kinds.label":"labels","label.kinds.entity":"entities","label.kinds.scene":"scenes","label.kinds.script":"scripts","label.kinds.automation":"automations","label.kinds.dashboard":"dashboards","label.event.tool_call":"Tool call","label.event.client_approved":"Application approved","label.event.client_denied":"Application denied","label.event.action_approved":"Call approved","label.event.action_denied":"Call denied","label.event.action_expired":"Approval expired","label.event.kill_switch":"Halt","label.event.grant_revoked":"Access revoked","label.event.rules":"Rules","label.event.change_undone":"Change undone","label.event.change_not_undone":"Change not undone","label.event.change_undo_failed":"Undo failed","label.decision.denied":"denied","label.decision.approved":"approved","label.decision.expired":"expired","label.decision.engaged":"halted","label.decision.released":"resumed","label.decision.filtered":"filtered","label.decision.undo":"undone","label.decision.bootstrap":"first rules","label.decision.created":"created","label.decision.applied":"applied","label.decision.accepted":"accepted","label.decision.reset":"reset","label.decision.profile":"profile {profile}","preset.read-everything.name":"Read everything","preset.read-everything.description":"Every application reads every entity and diagnoses the system. Denying the reading of an entity does not remove its name from the free text of a diagnosis.","preset.control-lights-and-switches.name":"Control lights and switches","preset.control-lights-and-switches.description":"Every application switches every light and every switch, without asking.","preset.configure-helpers.name":"Configure helpers","preset.configure-helpers.description":"Every application may propose a change to a helper; each one waits for your approval."};function Qe(n,e){return e===void 0?n:n.replace(/\{(\w+)\}/g,(t,r)=>Object.hasOwn(e,r)?String(e[r]):t)}function Ut(n,e,t,r,i){let o=new Intl.PluralRules(e).select(r),c=n[`${t}.${o}`]??n[`${t}.other`]??t;return Qe(c,{count:r,...i})}var Xe=(document.documentElement.lang||"").toLowerCase().split("-")[0]==="de"?"de":"en",Jt=Xe==="de"?It:Ge;function R(n){return Object.hasOwn(Ge,n)}function s(n,e){return Qe(Jt[n],e)}function y(n,e,t){return Ut(Jt,Xe,n,e,t)}var nn=new Intl.DateTimeFormat(Xe,{dateStyle:"medium",timeStyle:"medium"});function A(n){let e=new Date(n);return n===""||Number.isNaN(e.getTime())?n:nn.format(e)}function S(n){return n===""?"":n.replace("T"," ").replace(/(\.\d+)?Z$/,"")+" UTC"}var sn=document.querySelector('meta[name="airlock-token"]'),Bt=sn?.content??"";function Vt(n){return R(n.key)?s(n.key,n.params):n.key}function _e(n){let e=`stop.${n}`;return R(e)?s(e):n}function an(n){if(typeof n.key=="string"&&R(n.key)){let e=typeof n.params=="object"&&n.params!==null?n.params:void 0,t=s(n.key,e);return typeof n.detail=="string"&&n.detail!==""?s("common.error.detail",{message:t,detail:n.detail}):t}return typeof n.error=="string"&&n.error!==""?n.error:void 0}var Ye=class extends Error{status;constructor(e,t){super(t),this.status=e}};function $(n){return Kt(n,{headers:{"X-Airlock-Token":Bt,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function x(n,e){return Kt(n,{method:"POST",headers:{"X-Airlock-Token":Bt,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function Kt(n,e){let t=await fetch(n,e);if(!t.ok){let r=s("common.error.status",{status:t.status});try{r=an(await t.json())??r}catch{}throw new Ye(t.status,r)}return await t.json()}var Zt=()=>$("api/v1/status");function xe(n,e){let t=e?.toString()??"";return t?`${n}?${t}`:n}var et=["read","control","configure:entity","configure:helper","configure:scene","configure:script","configure:automation"],U=()=>$("api/v1/clients");async function Ae(){let n=await U(),e=[];for(let t of n.clients??[])e.some(r=>r.id===t.id&&r.profile===t.profile)||e.push(t);return e.sort((t,r)=>t.id===r.id?t.profile.localeCompare(r.profile):t.id<r.id?-1:1),{clients:e}}var Gt=()=>$("api/v1/clients/waiting");function Qt(n,e,t){return x("api/v1/clients/decide",{code:n,approve:e,profile:t})}function Xt(n){return x("api/v1/halt",{engage:n})}var Yt=()=>$("api/v1/preferences");function er(n){return x("api/v1/preferences",{language:n})}function tr(n){return x("api/v1/clients/revoke",{grant:n})}var rr=n=>$(xe("api/v1/in-force",n));function nr(n,e){let t=new URLSearchParams({entity:n,client:e});return $(`api/v1/explain?${t.toString()}`)}var sr=()=>$("api/v1/tools");function ir(n,e,t){return x("api/v1/what-if",{client:n,tool:e,arguments:t})}var ae=n=>$(xe("api/v1/audit",n)),ar=n=>$(xe("api/v1/changes",n));function Se(n){return x("api/v1/changes/undo",{id:n})}var V=n=>$(xe("api/v1/written",n)),or=()=>$("api/v1/filters");function lr(n,e,t){return x("api/v1/filters",{view:n,name:e,query:t})}function cr(n,e){return x("api/v1/filters/delete",{view:n,name:e})}var K=()=>$("api/v1/approvals");function dr(n,e){return x("api/v1/approvals/decide",{id:n,approve:e})}var Z=()=>$("api/v1/rules");function ur(n,e){return x("api/v1/rules/check",{base:n,rules:e})}function hr(n,e,t){return x("api/v1/rules",{base:n,rules:e,shown:t})}function pr(n){return x("api/v1/rules/accept",{shown:n})}function gr(){return x("api/v1/rules/reset",{})}var fr=()=>$("api/v1/presets");function N(n,e){let t=`${n}${e}`;return R(t)?s(t):void 0}function C(n){return N("label.effect.",n)??n}var mr="configure:";function E(n){if(n.startsWith(mr)){let e=n.slice(mr.length),t=N("label.kinds.",e);return t===void 0?n:s("label.class.configure",{kinds:t})}return N("label.class.",n)??n}function k(n){return N("label.kind.",n)??n}function br(n){return s("label.named",{name:n})}function oe(n){return N("label.event.",n)??n}var vr="profile ";function le(n){return n.startsWith(vr)?s("label.decision.profile",{profile:n.slice(vr.length)}):N("label.effect.",n)??N("label.decision.",n)??N("stop.",n)??n}var on=1e4;function ln(n){return n<60?s("common.age.seconds",{s:n}):s("common.age.minutes",{m:Math.floor(n/60),s:n%60})}function cn(n){return n.change?n.change.creation?s("approvals.verb.creates"):s(n.change.deletion?"approvals.verb.deletes":"approvals.verb.changes"):""}var tt=class extends g{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},on)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await K();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await dr(e,t),this.message=t?s("approvals.done.approved"):s("approvals.done.denied"),this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",await this.load()}}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderList(this.waiting):l}
    `}renderList(e){return e.length===0?a`<p>${s("approvals.empty")}</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return a`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(r=>a`<dt>${s("common.label.entity")}</dt>
              <dd>${r.id}${r.name?` — ${r.name}`:""}</dd>
              <dt>${s("approvals.label.state_now")}</dt>
              <dd>${r.known?r.state:s("approvals.state_unknown")}</dd>
              ${r.rules?.length?a`<dt>${s("approvals.label.decided_by")}</dt>
                    <dd>
                      ${r.use==="control"?`${s("approvals.use.control")}: `:""}${r.use==="read"?`${s("approvals.use.read")}: `:""}${r.rules.join(", ")}
                    </dd>`:l}`)}
        ${t?a`<dt>${cn(e)}</dt>
              <dd>${k(t.kind)}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:l}
        <dt>${s("approvals.label.requested_by")}</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>${s("common.label.tool")}</dt>
        <dd>${e.tool}</dd>
        <dt>${s("approvals.label.arguments")}</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>${s("common.label.waiting_since")}</dt>
        <dd>${ln(e.waiting_seconds)}</dd>
      </dl>
      ${t?a`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${s("common.column.field")}</th>
                    <th>${t.creation?"—":s("approvals.column.now")}</th>
                    <th>${t.deletion?"—":s("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(r=>this.renderRow(r))}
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
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-approvals",tt);var rt=[25,50,200],Ee=rt[0],dn=300,un=new Set(["q","limit","after"]);function G(){let n=location.hash.replace(/^#\/?/,""),e=n.indexOf("?");return e<0?[n,""]:[n.slice(0,e),n.slice(e+1)]}var D=p`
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
  .list-bar input,
  .list-bar select,
  .list-bar button,
  .facet-panel button,
  .saved button,
  .saved input,
  .chips button,
  .list-pager button,
  .list-pager select {
    font: inherit;
    color: var(--primary-text-color);
    background: var(--card-background-color);
    border: 1px solid var(--divider-color);
    border-radius: 4px;
    padding: var(--ha-space-1) var(--ha-space-2);
  }
  .list-bar button,
  .chips button,
  .saved button,
  .list-pager button {
    cursor: pointer;
  }
  .list-pager button:disabled,
  .saved button:disabled {
    cursor: default;
    color: var(--secondary-text-color);
  }
  details.facet {
    position: relative;
  }
  details.facet > summary {
    list-style: none;
    cursor: pointer;
    border: 1px solid var(--divider-color);
    border-radius: 16px;
    padding: var(--ha-space-1) var(--ha-space-3);
    background: var(--card-background-color);
    white-space: nowrap;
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
    border-radius: 8px;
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
  .chip-filter {
    display: inline-flex;
    gap: var(--ha-space-1);
    align-items: center;
    border-radius: 16px;
    padding: 0 0 0 var(--ha-space-2);
    background: var(--secondary-background-color);
    font-size: var(--ha-font-size-s);
  }
  .chip-filter button {
    border: none;
    background: none;
    padding: 0 var(--ha-space-2);
  }
  .saved .chip-filter button.apply {
    padding: 0;
    color: var(--primary-color);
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
  .list-alert {
    border-left: 4px solid var(--error-color);
    padding: var(--ha-space-2) var(--ha-space-3);
    background: var(--secondary-background-color);
    margin-bottom: var(--ha-space-3);
  }
`,nt=class extends g{static properties={view:{},route:{},layout:{},facets:{attribute:!1},fetch:{attribute:!1},extra:{attribute:!1},renderItem:{attribute:!1},renderDetail:{attribute:!1},key:{attribute:!1},groupOf:{attribute:!1},facetLabel:{attribute:!1},onExpand:{attribute:!1},empty:{},answer:{state:!0},error:{state:!0},loading:{state:!0},q:{state:!0},selected:{state:!0},limit:{state:!0},cursors:{state:!0},open:{state:!0},saved:{state:!0},savedError:{state:!0},naming:{state:!0}};request=0;started=!1;extraText="";searchTimer;onHash=()=>this.adoptHash();constructor(){super(),this.view="audit",this.route="",this.layout="chips",this.facets=[],this.fetch=void 0,this.extra=void 0,this.renderItem=()=>l,this.renderDetail=void 0,this.key=e=>String(e),this.groupOf=void 0,this.facetLabel=void 0,this.onExpand=void 0,this.empty="",this.answer=void 0,this.error="",this.loading=!1,this.q="",this.selected=new Map,this.limit=Ee,this.cursors=[""],this.open=new Set,this.saved=[],this.savedError="",this.naming=!1}createRenderRoot(){return this}connectedCallback(){super.connectedCallback(),window.addEventListener("hashchange",this.onHash)}disconnectedCallback(){super.disconnectedCallback(),window.removeEventListener("hashchange",this.onHash),window.clearTimeout(this.searchTimer)}willUpdate(e){if(!e.has("extra"))return;let t=this.extra?.toString()??"";t!==this.extraText&&(this.extraText=t,this.started&&this.first())}updated(){if(this.started||this.fetch===void 0)return;this.started=!0;let[e,t]=G();e===this.route&&this.setQuery(t),this.loadSaved(),this.load()}reload(){this.load()}adoptHash(){let[e,t]=G();if(!(e!==this.route||t===this.queryText())){if(t===""){this.writeHash();return}this.setQuery(t),this.first()}}setQuery(e){let t=new URLSearchParams(e),r=new Map;for(let[o,c]of t){if(un.has(o)||c==="")continue;let d=r.get(o)??[];d.includes(c)||d.push(c),r.set(o,d)}this.selected=r,this.q=t.get("q")??"";let i=Number(t.get("limit")??Ee);this.limit=rt.includes(i)?i:Ee}query(){let e=new URLSearchParams;this.q.trim()!==""&&e.set("q",this.q.trim());for(let[t,r]of this.selected)for(let i of r)e.append(t,i);return this.limit!==Ee&&e.set("limit",String(this.limit)),e}queryText(){return this.query().toString()}writeHash(){let[e]=G();if(e!==this.route)return;let t=this.queryText();history.replaceState(null,"",`#/${this.route}${t?`?${t}`:""}`)}filtered(){return this.q.trim()!==""||this.selected.size>0}first(){this.cursors=[""],this.open=new Set,this.writeHash(),this.load()}async load(){let e=this.fetch;if(e===void 0)return;let t=++this.request,r=this.query();r.set("limit",String(this.limit));for(let[o,c]of this.extra??[])r.append(o,c);let i=this.cursors[this.cursors.length-1]??"";i!==""&&r.set("after",i),this.loading=!0;try{let o=await e(r);if(t!==this.request)return;this.answer=o,this.error="",this.dispatchEvent(new CustomEvent("airlock-list-answer",{detail:o}))}catch(o){t===this.request&&(this.answer=void 0,this.error=o instanceof Error?o.message:String(o),i!==""&&(this.cursors=[""],this.load()))}finally{t===this.request&&(this.loading=!1)}}async loadSaved(){try{this.saved=(await or()).filters[this.view]??[],this.savedError=""}catch(e){this.savedError=e instanceof Error?e.message:String(e)}}onSearch(e){this.q=e.target.value,this.cursors=[""],window.clearTimeout(this.searchTimer),this.searchTimer=window.setTimeout(()=>this.first(),dn)}toggle(e,t){let r=new Map(this.selected),i=r.get(e)??[],o=i.includes(t)?i.filter(c=>c!==t):[...i,t];o.length>0?r.set(e,o):r.delete(e),this.selected=r,this.first()}clear(){window.clearTimeout(this.searchTimer),this.q="",this.selected=new Map,this.first()}onLimit(e){this.limit=Number(e.target.value),this.first()}older(){let e=this.answer?.next??"";e!==""&&(this.cursors=[...this.cursors,e],this.open=new Set,this.load())}newer(){this.cursors.length<=1||(this.cursors=this.cursors.slice(0,-1),this.open=new Set,this.load())}applySaved(e){this.setQuery(e.query),this.first()}async save(e){e.preventDefault();let t=new FormData(e.target),r=String(t.get("name")??"").trim();if(r!=="")try{this.saved=(await lr(this.view,r,this.queryText())).filters[this.view]??[],this.savedError="",this.naming=!1}catch(i){this.savedError=i instanceof Error?i.message:String(i)}}async removeSaved(e){try{this.saved=(await cr(this.view,e.name)).filters[this.view]??[],this.savedError=""}catch(t){this.savedError=t instanceof Error?t.message:String(t)}}toggleRow(e){let t=this.key(e),r=new Set(this.open);r.has(t)?r.delete(t):(r.add(t),this.onExpand?.(e)),this.open=r}label(e,t){return this.facetLabel?.(e,t)||t.name||t.value||s("list.value.none")}values(e){let r=[...this.answer?.facets?.[e]??[]];for(let i of this.selected.get(e)??[])r.some(o=>o.value===i)||r.push({value:i,count:0});return r}render(){let e=this.layout==="columns"?l:this.facets.map(r=>this.renderFacetChip(r)),t=a`
      <div class="list-bar">
        <input
          type="search"
          .value=${this.q}
          placeholder=${s("list.search")}
          aria-label=${s("list.search")}
          autocomplete="off"
          @input=${this.onSearch}
        />
        ${e}
      </div>
      ${this.renderSelection()} ${this.renderSaved()}
      ${this.error?a`<div class="list-alert" role="alert">${this.error}</div>`:l}
      ${this.answer?this.renderAnswer(this.answer):this.loading?a`<p class="list-note">${s("list.loading")}</p>`:l}
    `;return this.layout!=="columns"?t:a`<div class="list-columns">
      <aside>${this.facets.map(r=>this.renderFacetColumn(r))}</aside>
      <div>${t}</div>
    </div>`}renderValue(e,t){let r=(this.selected.get(e)??[]).includes(t.value);return a`<label class="facet-value">
      <input type="checkbox" .checked=${r} @change=${()=>this.toggle(e,t.value)} />
      <span class="name">${this.label(e,t)}</span>
      <span class="count">${t.count}</span>
    </label>`}renderFacetChip(e){let t=this.values(e.name),r=(this.selected.get(e.name)??[]).length;return a`<details class="facet ${r>0?"active":""}">
      <summary>${e.label}${r>0?` (${r})`:""} ▾</summary>
      <div class="facet-panel">
        ${t.length===0?a`<span class="list-note">${s("list.facet.none")}</span>`:t.map(i=>this.renderValue(e.name,i))}
      </div>
    </details>`}renderFacetColumn(e){let t=this.values(e.name);return a`<h4>${e.label}</h4>
      <div class="facet-values">
        ${t.length===0?a`<span class="list-note">${s("list.facet.none")}</span>`:t.map(r=>this.renderValue(e.name,r))}
      </div>`}renderSelection(){if(!this.filtered())return l;let e=[];for(let t of this.facets)for(let r of this.selected.get(t.name)??[]){let i=this.values(t.name).find(o=>o.value===r)??{value:r,count:0};e.push(a`<span class="chip-filter"
          >${t.label}: ${this.label(t.name,i)}<button
            type="button"
            aria-label=${s("list.filter.remove")}
            @click=${()=>this.toggle(t.name,r)}
          >
            ×
          </button></span
        >`)}return a`<div class="chips">
      ${e}
      <button type="button" @click=${this.clear}>${s("list.filter.clear")}</button>
    </div>`}renderSaved(){return a`<div class="saved">
      ${this.saved.length>0?a`<span class="list-note">${s("list.saved.label")}</span>`:l}
      ${this.saved.map(e=>a`<span class="chip-filter"
            ><button type="button" class="apply" title=${e.query} @click=${()=>this.applySaved(e)}>${e.name}</button
            ><button type="button" aria-label=${s("list.saved.delete",{name:e.name})} @click=${()=>{this.removeSaved(e)}}>
              ×
            </button></span
          >`)}
      ${this.naming?a`<form @submit=${this.save}>
            <input name="name" maxlength="64" required placeholder=${s("list.saved.name")} aria-label=${s("list.saved.name")} />
            <button type="submit">${s("list.saved.store")}</button>
            <button type="button" @click=${()=>this.naming=!1}>${s("common.cancel")}</button>
          </form>`:this.filtered()?a`<button type="button" @click=${()=>this.naming=!0}>${s("list.saved.save")}</button>`:l}
      ${this.savedError?a`<span class="list-alert" role="alert">${this.savedError}</span>`:l}
    </div>`}renderAnswer(e){let t=e.items??[],r=this.renderPager(e,t.length);if(t.length===0){let i=this.cursors.length>1?s("list.empty_older"):this.filtered()?s("list.empty_filtered"):this.empty;return a`${this.cursors.length>1?r:l}
        <p>${i}</p>`}return a`${r}
      <div class="list-rows">${this.renderRows(t)}</div>
      ${r}`}renderRows(e){let t=[],r;for(let i of e){if(this.groupOf!==void 0){let o=this.groupOf(i);o!==r&&(r=o,t.push(a`<div class="list-group">${o}</div>`))}t.push(this.renderRow(i))}return t}renderRow(e){if(this.renderDetail===void 0)return a`<div class="list-row">${this.renderItem(e)}</div>`;let t=this.open.has(this.key(e));return a`<div class="list-row expandable ${t?"open":""}">
      <div
        class="list-line"
        role="button"
        tabindex="0"
        aria-expanded=${t?"true":"false"}
        @click=${()=>this.toggleRow(e)}
        @keydown=${r=>{(r.key==="Enter"||r.key===" ")&&(r.preventDefault(),this.toggleRow(e))}}
      >
        ${this.renderItem(e)}
      </div>
      ${t?a`<div class="list-detail">${this.renderDetail(e)}</div>`:l}
    </div>`}renderPager(e,t){let r=(this.cursors.length-1)*this.limit,i=t>0?r+1:0;return a`<div class="list-pager">
      <span class="list-count">${s("list.count",{from:i,to:r+t,total:e.total})}</span>
      <span class="spacer"></span>
      <button type="button" ?disabled=${this.loading||this.cursors.length<=1} @click=${this.newer}>${s("list.newer")}</button>
      <button type="button" ?disabled=${this.loading||(e.next??"")===""} @click=${this.older}>${s("list.older")}</button>
      <select aria-label=${s("list.page_size")} @change=${this.onLimit}>
        ${rt.map(o=>a`<option value=${o} ?selected=${o===this.limit}>${s("list.per_page",{count:o})}</option>`)}
      </select>
    </div>`}};customElements.define("airlock-list",nt);var wr=400;function hn(n){if(n==null)return"";let e=JSON.stringify(n),t=Array.from(e);return t.length>wr?`${t.slice(0,wr).join("")} …`:e}async function ce(){let n=new Map;try{for(let e of(await U()).clients??[])e.name&&n.set(e.id,e.name)}catch{}return n}var st=class extends g{static properties={chain:{state:!0},names:{state:!0}};fetchList=e=>ae(e);constructor(){super(),this.chain=void 0,this.names=new Map}static styles=[D,p`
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
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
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
    `];connectedCallback(){super.connectedCallback(),ce().then(e=>this.names=e)}reload(){this.renderRoot.querySelector("airlock-list")?.reload()}onAnswer(e){let t={verified:e.detail.verified};e.detail.broken!==void 0&&(t.broken=e.detail.broken),this.chain=t}clientLabel(e){let t=this.names.get(e);return t?`${t} (${e})`:e}render(){let e=[{name:"decision",label:s("audit.label.decision")},{name:"client",label:s("common.label.application")},{name:"tool",label:s("audit.label.tool")},{name:"event",label:s("audit.column.event")},{name:"rule",label:s("list.facet.rule")}];return a`
      ${this.chain?this.renderChain(this.chain):l}
      <p class="note">${s("audit.note")}</p>
      <airlock-list
        view="audit"
        route="activity/audit"
        layout="chips"
        .empty=${s("audit.empty")}
        .facets=${e}
        .fetch=${this.fetchList}
        .key=${t=>String(t.seq)}
        .renderItem=${t=>this.renderRecord(t)}
        .renderDetail=${t=>this.renderDetail(t)}
        .facetLabel=${(t,r)=>this.facetLabel(t,r.value)}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}facetLabel(e,t){switch(e){case"client":return this.clientLabel(t);case"decision":return t?le(t):"";case"event":return t?oe(t):""}return""}renderChain(e){return e.broken?a`<div class="alert" role="alert">
          <strong>${s("audit.broken.title")}</strong> ${s("audit.broken.detail",{reason:e.broken})}
        </div>`:a`<p class="ok">${y("audit.intact",e.verified)}</p>`}renderRecord(e){return a`<div class="record">
      <span>${e.seq}</span>
      <span title=${S(e.time)}>${A(e.time)}</span>
      <span>${oe(e.event)}${e.client?a`<br /><small>${this.clientLabel(e.client)}</small>`:l}</span>
      <span>${e.tool??""}</span>
      <span class=${e.decision==="deny"?"deny":""}
        >${e.decision?le(e.decision):""}${e.omitted?` · ${s("audit.omitted",{count:e.omitted})}`:""}</span
      >
    </div>`}renderDetail(e){let t=hn(e.arguments),r=e.rules??[];return a`<dl>
      ${t?a`<dt>${s("audit.label.arguments")}</dt>
            <dd><code>${t}</code></dd>`:l}
      ${r.length>0?a`<dt>${s("common.label.rules")}</dt>
            <dd>${r.join(", ")}</dd>`:l}
      ${e.approver?a`<dt>${s("approvals.label.decided_by")}</dt>
            <dd>${e.approver}</dd>`:l}
      ${e.result?a`<dt>${s("audit.column.result")}</dt>
            <dd>${e.result}</dd>`:l}
      ${e.duration_ms?a`<dt>${s("audit.label.duration")}</dt>
            <dd>${s("audit.duration",{ms:e.duration_ms})}</dd>`:l}
      ${e.diff?a`<dt>${s("audit.label.diff")}</dt>
            <dd><code>${e.diff}</code></dd>`:l}
      ${e.rules_hash?a`<dt>${s("audit.label.rules_hash")}</dt>
            <dd><code>${e.rules_hash}</code></dd>`:l}
      <dt>${s("audit.label.hash")}</dt>
      <dd><code>${e.hash}</code></dd>
    </dl>`}};customElements.define("airlock-audit",st);var it=class extends g{static properties={header:{},collapsible:{type:Boolean}};constructor(){super(),this.header="",this.collapsible=!1}static styles=p`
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
      font-size: var(--ha-font-size-xl);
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",it);var at=p`
  .effect {
    display: inline-block;
    border-radius: 999px;
    padding: 0 8px;
    font-size: 12px;
    white-space: nowrap;
  }
  .effect.allow {
    background: color-mix(in srgb, var(--success-color) 20%, transparent);
  }
  .effect.ask {
    background: color-mix(in srgb, var(--warning-color) 20%, transparent);
  }
  .effect.deny {
    background: color-mix(in srgb, var(--error-color) 20%, transparent);
  }
`;function de(n){return a`<span class="effect ${n==="allow"||n==="ask"||n==="deny"?n:""}">${C(n)}</span>`}var Re=p`
  ${at}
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
`;function Q(n){let e=n.rules??[];return a`${n.effect?de(n.effect):l}${n.no_match?a`<span class="marker">${s("cell.no_rule")}</span>`:l}${n.raised?a`<span class="marker">${s("cell.raised")}</span>`:l}
    ${n.stop?a`<span class="rules">${s("cell.stop",{stop:_e(n.stop)})}</span>`:e.length>0?a`<span class="rules">${e.join(", ")}</span>`:l}`}var Ce=p`
  .confirm {
    color: var(--error-color);
    margin: var(--ha-space-2) 0;
  }
  button.stop {
    color: var(--error-color);
    border-color: var(--error-color);
  }
`;function Te(n){if(n.confirm!==n.id)return a`<button ?disabled=${n.busy!==""} @click=${n.press}>
      ${n.busy===n.id?s("changes.button.undoing"):s("changes.button.undo")}
    </button>`;let e=n.creation?s("changes.undo.deletes",{what:n.what}):s("changes.undo.restores",{what:n.what});return a`<p class="confirm" role="alert">${e}</p>
    <button class="stop" ?disabled=${n.busy!==""} @click=${n.press}>${s("changes.button.undo_confirm")}</button>
    <button @click=${n.cancel}>${s("common.cancel")}</button>`}function Le(n,e,t){return t?`${k(n)} ${br(t)}`:e?`${k(n)} ${e}`:k(n)}function yr(n){let e=n.object??"",t=n.name_before??"",r=n.name_after??"",i=k(n.kind),o=`${i}${e?` ${e}`:""}`;if(n.creation)return e&&r?s("changes.title.created_named",{kind:i,name:r,object:e}):s("changes.title.created",{what:o});if(n.deletion)return e&&t?s("changes.title.deleted_named",{kind:i,name:t,object:e}):s("changes.title.deleted",{what:o});if(e&&t&&r&&t!==r)return s("changes.title.renamed",{kind:i,before:t,after:r,object:e});let c=r||t;return e&&c?s("changes.title.changed_named",{kind:i,name:c,object:e}):s("changes.title.changed",{what:o})}function pn(n){let e=n.change;return Le(e.kind,e.object??"",e.name_after||e.name_before||"")}function gn(n){let e=`changes.check.${n}`;return R(e)?s(e):n}function fn(n){let e=`list.change_state.${n}`;return R(e)?s(e):n}var ot=class extends g{static properties={names:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},confirm:{state:!0},revision:{attribute:!1}};fetchList=e=>ar(e);constructor(){super(),this.names=new Map,this.failure="",this.message="",this.busy="",this.confirm="",this.revision=void 0}static styles=[Ce,D,p`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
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
  `];connectedCallback(){super.connectedCallback(),ce().then(e=>this.names=e)}updated(e){e.has("revision")&&e.get("revision")!==void 0&&this.load()}load(){this.renderRoot.querySelector("airlock-list")?.reload()}async undo(e){if(this.busy===""){if(this.confirm!==e){this.confirm=e;return}this.confirm="",this.busy=e;try{await Se(e),this.message=s("changes.done"),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t),this.busy="",this.load()}}}clientLabel(e,t){let r=t||this.names.get(e);return r?`${r} (${e})`:e}render(){let e=[{name:"kind",label:s("list.facet.kind")},{name:"client",label:s("common.label.application")},{name:"tool",label:s("common.label.tool")},{name:"state",label:s("list.facet.state")}];return a`
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      <p class="note">${s("changes.note")}</p>
      <airlock-list
        view="changes"
        route="activity/changes"
        layout="chips"
        .empty=${s("changes.empty")}
        .facets=${e}
        .fetch=${this.fetchList}
        .key=${t=>t.id}
        .renderItem=${t=>this.renderChange(t)}
        .facetLabel=${(t,r)=>t==="client"?this.clientLabel(r.value,r.name):t==="state"?fn(r.value):t==="kind"?k(r.value):""}
      ></airlock-list>
    `}renderChange(e){let t=e.change;return a`<section>
      <p>
        <strong>${yr(t)}</strong>
        ${e.failed?a`<span class="warn">${s("changes.not_made",{reason:e.failed})}</span>`:e.undone?a`${s("changes.undone")} <span title=${S(e.undone.time)}>${A(e.undone.time)}</span>
                <small title=${e.undone.by}>${s("common.by",{name:e.undone.by_name||e.undone.by})}</small>`:l}
        ${e.unconfirmed?a`<span class="warn">${s("changes.unconfirmed",{reason:e.unconfirmed})}</span>`:l}
        <br /><small
          ><span title=${S(e.time)}>${A(e.time)}</span> ·
          ${this.clientLabel(e.client,e.client_name)} · ${e.tool}</small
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
              ${t.rows.map(r=>this.renderRow(r))}
            </tbody>
          </table>
        </div>
      </details>
      ${e.check&&e.check!=="as_left"?a`<p class=${e.undoable?"note":"warn"} title=${e.check_detail??""}>${gn(e.check)}</p>`:l}
      ${e.undoable?Te({id:e.id,what:pn(e),creation:t.creation,busy:this.busy,confirm:this.confirm,press:()=>{this.undo(e.id)},cancel:()=>this.confirm=""}):l}
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-changes",ot);function mn(n){let e;return n.decision==="deny"?e=n.rules.length>0?s("written.denied",{rules:n.rules.join(", ")}):s("written.no_rule"):e=n.decision?_e(n.decision):"",n.place&&(e+=` ${s("written.at",{place:n.place})}`),e}function vn(n){let e=(n.view?.rows??[]).filter(t=>t.changed).map(t=>t.field);return e.length>0?s("written.changed_since_fields",{fields:e.join(", ")}):s("written.changed_since")}var lt=class extends g{static properties={names:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0},confirm:{state:!0},rulesHash:{attribute:!1},revision:{attribute:!1}};fetchList=e=>V(e);constructor(){super(),this.names=new Map,this.failure="",this.message="",this.busy="",this.confirm="",this.rulesHash=void 0,this.revision=void 0}static styles=[Ce,D,p`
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
    .top {
      margin-bottom: var(--ha-space-3);
    }
  `];connectedCallback(){super.connectedCallback(),ce().then(e=>this.names=e)}updated(e){(e.has("rulesHash")&&e.get("rulesHash")!==void 0||e.has("revision")&&e.get("revision")!==void 0)&&this.load()}load(){this.renderRoot.querySelector("airlock-list")?.reload()}onAnswer(e){let t=e.detail.flagged;this.dispatchEvent(new CustomEvent("airlock-written-flagged",{detail:t,bubbles:!0,composed:!0}))}clientLabel(e,t){let r=t||this.names.get(e);return r?`${r} (${e})`:e}async undo(e){if(this.busy===""){if(this.confirm!==e){this.confirm=e;return}this.confirm="",this.busy=e;try{await Se(e),this.message=s("changes.done"),this.failure="",this.busy="",this.dispatchEvent(new CustomEvent("airlock-changes-changed",{bubbles:!0,composed:!0}))}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t),this.busy="",this.load()}}}render(){let e=[{name:"state",label:s("list.facet.state")},{name:"kind",label:s("list.facet.kind")},{name:"client",label:s("common.label.application")}];return a`
      <div class="top">
        <button ?disabled=${this.busy!==""} @click=${()=>this.load()}>${s("written.load")}</button>
      </div>
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      <p class="note">${s("written.note")}</p>
      <airlock-list
        view="written"
        route="activity/written"
        layout="chips"
        .empty=${s("written.empty")}
        .facets=${e}
        .fetch=${this.fetchList}
        .key=${t=>t.change}
        .renderItem=${t=>this.renderItem(t)}
        .facetLabel=${(t,r)=>t==="client"?this.clientLabel(r.value,r.name):t==="kind"?k(r.value):""}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `}renderItem(e){let t=e.object||e.key||"",r=e.view?.name_after||e.view?.name_before||"";return a`<section class=${e.state}>
      <p>
        <strong
          >${r&&t?s("written.title_named",{kind:k(e.kind),name:r,what:t}):s("written.title",{kind:k(e.kind),what:t})}</strong
        >
        — <span class=${e.state==="flagged"?"warn":""}>${s(`written.state.${e.state}`)}</span>
        ${e.state==="flagged"||e.state==="undecided"?a`<br />${mn(e)}`:l}
        ${e.state==="undecided"&&e.reason?a`<br /><small>${e.reason}</small>`:l}
        <br /><small
          ><span title=${S(e.time)}>${A(e.time)}</span> ·
          ${this.clientLabel(e.client,e.client_name)} · ${e.tool}</small
        >
      </p>
      ${e.object?l:a`<p class="note">${s("written.object_unknown")}</p>`}
      ${e.changed_since?a`<p class="warn">${vn(e)}</p>`:l}
      ${e.state==="allowed"&&e.entities.length>0?a`<ul>
            ${e.entities.map(i=>a`<li>
                  <code>${i.id}</code>${i.name?` (${i.name})`:""} ${i.use?s(`approvals.use.${i.use}`):""}
                  ${i.rules&&i.rules.length>0?a`<small>${i.rules.join(", ")}</small>`:l}
                </li>`)}
          </ul>`:l}
      ${e.view?a`<details>
            <summary>${s("written.details")}</summary>
            <div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${s("common.column.field")}</th>
                    <th>${s("written.column.written")}</th>
                    <th>${s("written.column.now")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${e.view.rows.map(i=>this.renderRow(i))}
                </tbody>
              </table>
            </div>
          </details>`:l}
      ${e.changed_since?l:Te({id:e.change,what:Le(e.kind,t,r),creation:e.creation,busy:this.busy,confirm:this.confirm,press:()=>{this.undo(e.change)},cancel:()=>this.confirm=""})}
    </section>`}renderRow(e){return a`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?a`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?a`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-written",lt);var $r={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},kr=n=>(...e)=>({_$litDirective$:n,values:e}),Pe=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:bn}=Wt,_r=n=>n;var xr=()=>document.createComment(""),X=(n,e,t)=>{let r=n._$AA.parentNode,i=e===void 0?n._$AB:e._$AA;if(t===void 0){let o=r.insertBefore(xr(),i),c=r.insertBefore(xr(),i);t=new bn(o,c,n,n.options)}else{let o=t._$AB.nextSibling,c=t._$AM,d=c!==n;if(d){let u;t._$AQ?.(n),t._$AM=n,t._$AP!==void 0&&(u=n._$AU)!==c._$AU&&t._$AP(u)}if(o!==i||d){let u=t._$AA;for(;u!==o;){let m=_r(u).nextSibling;_r(r).insertBefore(u,i),u=m}}}return t},j=(n,e,t=n)=>(n._$AI(e,t),n),wn={},Ar=(n,e=wn)=>n._$AH=e,Sr=n=>n._$AH,ze=n=>{n._$AR(),n._$AA.remove()};var Er=(n,e,t)=>{let r=new Map;for(let i=e;i<=t;i++)r.set(n[i],i);return r},ue=kr(class extends Pe{constructor(n){if(super(n),n.type!==$r.CHILD)throw Error("repeat() can only be used in text expressions")}dt(n,e,t){let r;t===void 0?t=e:e!==void 0&&(r=e);let i=[],o=[],c=0;for(let d of n)i[c]=r?r(d,c):c,o[c]=t(d,c),c++;return{values:o,keys:i}}render(n,e,t){return this.dt(n,e,t).values}update(n,[e,t,r]){let i=Sr(n),{values:o,keys:c}=this.dt(e,t,r);if(!Array.isArray(i))return this.ut=c,o;let d=this.ut??=[],u=[],m,b,h=0,v=i.length-1,f=0,w=o.length-1;for(;h<=v&&f<=w;)if(i[h]===null)h++;else if(i[v]===null)v--;else if(d[h]===c[f])u[f]=j(i[h],o[f]),h++,f++;else if(d[v]===c[w])u[w]=j(i[v],o[w]),v--,w--;else if(d[h]===c[w])u[w]=j(i[h],o[w]),X(n,u[w+1],i[h]),h++,w--;else if(d[v]===c[f])u[f]=j(i[v],o[f]),X(n,i[h],i[v]),v--,f++;else if(m===void 0&&(m=Er(c,f,w),b=Er(d,h,v)),m.has(d[h]))if(m.has(d[v])){let T=b.get(c[f]),Me=T!==void 0?i[T]:null;if(Me===null){let _t=X(n,i[h]);j(_t,o[f]),u[f]=_t}else u[f]=j(Me,o[f]),X(n,i[h],Me),i[T]=null;f++}else ze(i[v]),v--;else ze(i[h]),h++;for(;f<=w;){let T=X(n,u[w+1]);j(T,o[f]),u[f++]=T}for(;h<=v;){let T=i[h++];T!==null&&ze(T)}return this.ut=c,Ar(n,u),z}});var yn=1e4;function $n(n){return n<60?s("common.age.seconds",{s:n}):s("common.age.minutes",{m:Math.floor(n/60),s:n%60})}var ct=class extends g{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},yn)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([Gt(),U()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=r.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let r=t?this.chosen[e]??"":"";this.press(e,async()=>(await Qt(e,t,r),t?s("clients.done.approved",{profile:r}):s("clients.done.denied")))}revoke(e){this.press(e,async()=>(await tr(e),s("clients.done.revoked")))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderWaiting(this.waiting):l}
      ${this.approved?this.renderApproved(this.approved):l}
    `}renderWaiting(e){return a`<h3>${s("clients.waiting.heading")}</h3>
      ${e.length===0?a`<p>${s("clients.waiting.empty")}</p>`:ue(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return a`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>${s("common.label.application")}</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>${s("clients.label.identified_by")}</dt>
        <dd>${e.client_host}</dd>
        <dt>${s("clients.label.answer_to")}</dt>
        <dd>
          ${e.redirect_host}${e.loopback?a` <span class="warn">${s("clients.loopback")}</span>`:l}
        </dd>
        <dt>${s("common.label.waiting_since")}</dt>
        <dd>${$n(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">${s("clients.note.approve_only")}</p>
      <label
        >${s("common.label.profile")}
        <select @change=${r=>this.onProfile(e.code,r)}>
          <option value="" ?selected=${t===""}>${s("clients.profile.choose")}</option>
          ${this.profiles.map(r=>a`<option value=${r} ?selected=${r===t}>${r}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?s("common.sending"):s("common.approve")}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>${s("common.deny")}</button>
    </section>`}renderApproved(e){return a`<h3>${s("clients.approved.heading")}</h3>
      ${e.length===0?a`<p>${s("clients.approved.empty")}</p>`:ue(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return a`<section>
      <dl>
        <dt>${s("common.label.application")}</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>${s("common.label.profile")}</dt>
        <dd>${e.profile}</dd>
        <dt>${s("clients.label.approved")}</dt>
        <dd title=${S(e.created)}>${A(e.created)}</dd>
        <dt>${s("clients.label.last_used")}</dt>
        <dd title=${S(e.last_used)}>${A(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?a`<p>${s("clients.revoke.confirm")}</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?s("common.sending"):s("clients.button.revoke")}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>${s("common.cancel")}</button>`:a`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>${s("clients.button.revoke_access")}</button>`}
    </section>`}};customElements.define("airlock-clients",ct);function dt(n,e){return e&&e!==n?`${e} (${n})`:n}var kn=["area","domain",""],ut=class extends g{static properties={clients:{state:!0},client:{state:!0},klass:{state:!0},group:{state:!0},answer:{state:!0},explains:{state:!0},error:{state:!0}};fetchList=e=>rr(e);constructor(){super(),this.clients=void 0,this.client="",this.klass="control",this.group="",this.answer=void 0,this.explains=new Map,this.error=""}static styles=[Re,D,p`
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
    select {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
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
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}async loadClients(){try{let e=await Ae();this.clients=e.clients??[],this.error="";let t=this.clients[0];t!==void 0&&this.client===""&&(this.client=t.id)}catch(e){this.clients=void 0,this.error=e instanceof Error?e.message:String(e)}}extra(){let e=new URLSearchParams({client:this.client,class:this.klass});return this.group!==""&&e.set("group",this.group),e}onAnswer(e){this.answer=e.detail}onChoice(e,t){let r=e.target.value;t==="client"?this.client=r:t==="class"?this.klass=r:this.group=r,this.explains=new Map,this.answer=void 0}async loadExplain(e){let t=this.client;try{let r=await nr(e,t);t===this.client&&(this.explains=new Map(this.explains).set(e,r))}catch(r){t===this.client&&(this.explains=new Map(this.explains).set(e,r instanceof Error?r.message:String(r)))}}render(){if(this.clients===void 0)return this.error?a`<div class="alert" role="alert">${this.error}</div>`:l;if(this.clients.length===0)return a`<p>${s("in_force.no_client")}</p>`;let e=[{name:"effect",label:s("in_force.facet.effect")},{name:"area",label:s("common.label.area")},{name:"floor",label:s("in_force.label.floor")},{name:"domain",label:s("in_force.label.domain")},{name:"label",label:s("in_force.label.labels")}];return a`
      <form @submit=${t=>t.preventDefault()}>
        <label class="control"
          >${s("common.label.application")}
          <select @change=${t=>this.onChoice(t,"client")}>
            ${this.clients.map(t=>a`<option value=${t.id} ?selected=${t.id===this.client}>
                  ${t.name||t.id} (${t.profile})
                </option>`)}
          </select>
        </label>
        <label class="control"
          >${s("in_force.label.class")}
          <select @change=${t=>this.onChoice(t,"class")}>
            ${et.map(t=>a`<option value=${t} ?selected=${t===this.klass}>${E(t)}</option>`)}
          </select>
        </label>
        <label class="control"
          >${s("in_force.label.group")}
          <select @change=${t=>this.onChoice(t,"group")}>
            ${kn.map(t=>a`<option value=${t} ?selected=${t===this.group}>${s(`in_force.group.${t||"none"}`)}</option>`)}
          </select>
        </label>
      </form>
      ${this.answer?this.renderMeta(this.answer):l}
      <airlock-list
        view="in-force"
        route="access/in-force"
        layout="columns"
        .empty=${s("in_force.no_entity")}
        .facets=${e}
        .facetLabel=${(t,r)=>t==="effect"&&r.value?C(r.value):""}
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
      <dt>${s("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
      <dt>${s("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${s("in_force.label.list_tools")}</dt>
      <dd>${Q(e.list_runs)}</dd>
    </dl>`}groupOf(e){return this.group==="domain"?e.domain:e.area?dt(e.area,e.area_name):s("in_force.group.no_area")}renderRow(e){let t=e.classes[this.klass];return a`<div class="entity-row">
      <span>${e.name?a`${e.name}<code>${e.entity_id}</code>`:a`<code>${e.entity_id}</code>`}</span>
      <span>${e.area?dt(e.area,e.area_name):a`<span class="absent">—</span>`}</span>
      <span>${t?Q(t):a`<span class="absent">—</span>`}</span>
    </div>`}renderDetail(e){let t=this.explains.get(e.entity_id);return t===void 0?a`<p>${s("in_force.loading")}</p>`:typeof t=="string"?a`<div class="alert" role="alert">${t}</div>`:this.renderExplain(t)}renderExplain(e){let t=e.target,r=i=>(i??[]).length>0?(i??[]).join(", "):"—";return a`<section>
      <dl class="meta">
        <dt>${s("in_force.label.in_registry")}</dt>
        <dd>${t.in_registry?s("in_force.yes"):s("in_force.no")}</dd>
        <dt>${s("in_force.label.devices")}</dt>
        <dd>${r(t.devices)}</dd>
        <dt>${s("common.label.area")}</dt>
        <dd>${t.area?dt(t.area,t.area_name):"—"}</dd>
        <dt>${s("in_force.label.floor")}</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>${s("in_force.label.labels")}</dt>
        <dd>${r(t.labels)}</dd>
        <dt>${s("in_force.label.device_class")}</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>${s("in_force.label.integration")}</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>${s("in_force.label.entity_category")}</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${et.map(i=>{let o=e.row.classes[i];if(o===void 0)return l;let c=e.matches[i]??[];return a`<h4>${E(i)}: ${Q(o)}</h4>
          ${c.length===0?a`<p class="absent">${s("in_force.no_rule")}</p>`:a`<ul>
                ${c.map(d=>a`<li><code>${d.rule}</code>: ${de(d.effect)}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",ut);function ht(n){return new URLSearchParams(n)}var pt=class extends g{static properties={active:{type:Boolean},counts:{state:!0},latest:{state:!0},error:{state:!0}};request=0;constructor(){super(),this.active=!1,this.counts=void 0,this.latest=void 0,this.error=""}static styles=p`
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
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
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
  `;updated(e){e.has("active")&&this.active&&this.load()}async load(){let e=++this.request;try{let[t,r,i,o,c]=await Promise.all([K(),V(ht({limit:"1"})),ae(ht({event:"tool_call",limit:"1"})),ae(ht({limit:"5"})),Z()]);if(e!==this.request)return;let d=(i.facets?.decision??[]).find(u=>u.value==="deny")?.count??0;this.counts={waiting:(t.approvals??[]).length,flagged:r.flagged,written:r.total,calls:i.total,denied:d,rules:c.count},this.latest=o.items??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.counts?this.renderCounts(this.counts):l}
      <airlock-card .header=${s("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${s("overview.latest")}>
        ${this.latest?this.renderLatest(this.latest):l}
        <a href="#/activity/audit">${s("overview.to_activity")}</a>
      </airlock-card>
    `}renderCounts(e){let t=(r,i,o,c=!1)=>a`<a class="tile ${c?"warn":""}" href=${r}
        ><span class="number">${i}</span><span class="label">${o}</span></a
      >`;return a`<div class="tiles">
      ${t("#/approvals",e.waiting,y("overview.waiting",e.waiting),e.waiting>0)}
      ${t("#/activity/written?state=flagged",e.flagged,y("overview.flagged",e.flagged,{total:e.written}),e.flagged>0)}
      ${t("#/activity/audit?event=tool_call",e.calls,y("overview.calls",e.calls))}
      ${t("#/activity/audit?event=tool_call&decision=deny",e.denied,y("overview.denied",e.denied))}
      ${t("#/rules",e.rules,y("overview.rules",e.rules))}
    </div>`}renderLatest(e){return e.length===0?a`<p>${s("audit.empty")}</p>`:a`<ul>
      ${e.map(t=>a`<li>
            <span title=${S(t.time)}>${A(t.time)}</span>
            <span>${oe(t.event)}${t.client?a`<br /><small>${t.client}</small>`:l}</span>
            <span>${t.tool??""}</span>
            <span class=${t.decision==="deny"?"deny":""}>${t.decision?le(t.decision):""}</span>
          </li>`)}
    </ul>`}};customElements.define("airlock-overview",pt);function Rr(n,e,t=50){let r=new URLSearchParams({kind:n,limit:String(t)});return e&&r.set("q",e),$(`api/v1/names?${r.toString()}`)}function Cr(n,e){let t=new URLSearchParams({kind:n});for(let r of e)t.append("ids",r);return $(`api/v1/names?${t.toString()}`)}async function Tr(){return(await Z()).classes}var he=["entities","domains","devices","areas","floors","labels","device_classes","integrations","entity_categories"],Ne=["allow","ask","deny"],H=class extends Error{};function O(n){return typeof n=="object"&&n!==null&&!Array.isArray(n)}function De(n){let e;try{e=JSON.parse(n)}catch(r){throw new H(r instanceof Error?r.message:String(r))}if(!O(e))throw new H("the rule set is not an object");let t=e.rules??[];if(!Array.isArray(t)||!t.every(r=>O(r)))throw new H("rules is not a list of objects");return e.rules=t,{set:e,rules:t}}function Lr(n){return n.set.rules=n.rules,JSON.stringify(n.set,null,2)}function _(n,e){let t=n[e];return typeof t=="string"?t:""}function Pr(n){let e=[];for(let t of["clients","subject","except"])t in n&&!O(n[t])&&e.push(t);return"classes"in n&&!Array.isArray(n.classes)&&e.push("classes"),e}function gt(n,e){let t=n[e];return O(t)?t:void 0}function zr(n,e){if(e in n&&!O(n[e]))throw new H(`${e} is not an object; edit the rule as text`);let t=gt(n,e);if(t)return t;let r={};return n[e]=r,r}function pe(n,e,t){let r=gt(n,e)?.[t];return Array.isArray(r)?r.filter(i=>typeof i=="string"):[]}function Nr(n,e,t,r){let i=zr(n,e),o=i[t],d=[...Array.isArray(o)?o.filter(u=>typeof u!="string"):[],...r];d.length===0?delete i[t]:i[t]=d}function je(n,e){return gt(n,e)?.all===!0}function Dr(n,e,t){let r=zr(n,e);t?r.all=!0:delete r.all}function He(n){let e=n.clients;if(O(e)){if(typeof e.client=="string"&&e.client!=="")return{kind:"client",client:e.client};if(typeof e.profile=="string"&&e.profile!=="")return{kind:"profile",profile:e.profile}}return{kind:"every"}}function jr(n,e){if("clients"in n&&!O(n.clients))throw new H("clients is not an object; edit the rule as text");let t=n.clients,r=O(t)?t:{};delete r.client,delete r.profile,e.kind==="client"?r.client=e.client:e.kind==="profile"&&(r.profile=e.profile),n.clients=r}function Y(n){let e=n.classes;return Array.isArray(e)?e.filter(t=>typeof t=="string"):[]}function Hr(n,e){if("classes"in n&&!Array.isArray(n.classes))throw new H("classes is not a list; edit the rule as text");let t=n.classes,r=Array.isArray(t)?t.filter(i=>typeof i!="string"):[];n.classes=[...r,...e]}function Or(n,e){let t=new Set(n.rules.map(o=>_(o,"id"))),r=e.toLowerCase().normalize("NFKD").replace(/[^a-z0-9]+/g,"-").replace(/^-+|-+$/g,"")||"rule",i=r;for(let o=2;t.has(i);o++)i=`${r}-${o}`;return{id:i,name:e,enabled:!1,clients:{},subject:{},except:{},classes:[],effect:"deny"}}var ft=class extends g{static properties={kind:{type:String},ids:{attribute:!1},label:{type:String},named:{state:!0},offered:{state:!0},query:{state:!0},failure:{state:!0}};timer;asked=0;constructor(){super(),this.kind="entities",this.ids=[],this.label="",this.named=new Map,this.offered=[],this.query="",this.failure=""}static styles=p`
    :host {
      display: block;
    }
    .chips {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-1, 4px);
      margin-bottom: var(--ha-space-1, 4px);
    }
    .chip {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      padding: 2px 4px 2px 8px;
      font-size: var(--ha-font-size-s, 13px);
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
    .chip button {
      border: 0;
      background: none;
      cursor: pointer;
      min-width: 32px;
      min-height: 32px;
      color: inherit;
    }
    input {
      width: 100%;
      box-sizing: border-box;
      padding: 6px 8px;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      font: inherit;
    }
    ul {
      list-style: none;
      margin: 4px 0 0;
      padding: 0;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      max-height: 220px;
      overflow-y: auto;
    }
    li button {
      display: block;
      width: 100%;
      text-align: left;
      border: 0;
      background: none;
      padding: 6px 8px;
      cursor: pointer;
      color: inherit;
      font: inherit;
    }
    li button:hover,
    li button:focus {
      background: var(--secondary-background-color);
    }
    .alert {
      color: var(--error-color);
      font-size: var(--ha-font-size-s, 13px);
    }
  `;offeredFor="";willUpdate(e){e.has("kind")&&e.get("kind")!==void 0&&(this.named=new Map,this.offered=[],this.offeredFor="",this.query="")}updated(e){(e.has("ids")||e.has("kind"))&&this.loadNamed()}disconnectedCallback(){super.disconnectedCallback(),clearTimeout(this.timer)}async loadNamed(){let e=this.ids.filter(t=>!this.named.has(t));if(e.length!==0)try{let t=await Cr(this.kind,e),r=new Map(this.named);for(let i of t.items)r.set(i.id,i);this.named=r,this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}}type(e){this.query=e.target.value,clearTimeout(this.timer),this.timer=setTimeout(()=>{this.search()},250)}async search(){let e=++this.asked,t=this.query.trim();if(!t){this.offered=[];return}try{let r=await Rr(this.kind,t,20);e===this.asked&&(this.offered=r.items.filter(i=>!this.ids.includes(i.id)),this.offeredFor=t,this.failure="")}catch(r){e===this.asked&&(this.failure=r instanceof Error?r.message:String(r))}}emit(e){this.dispatchEvent(new CustomEvent("ids-change",{detail:e}))}add(e){this.named=new Map(this.named).set(e.id,e),this.query="",this.offered=[],this.emit([...this.ids,e.id])}key(e){if(e.key!=="Enter")return;e.preventDefault();let t=this.offeredFor===this.query.trim()?this.offered[0]:void 0;if(t){this.add(t);return}let r=this.query.trim();r&&!this.ids.includes(r)&&(this.query="",this.emit([...this.ids,r]))}render(){return a`
      ${this.ids.length>0?a`<div class="chips">
            ${this.ids.map(e=>{let t=this.named.get(e),r=t!==void 0&&!t.known;return a`<span class="chip ${r?"unknown":""}">
                ${t?.name?a`${t.name} <span class="id">${e}</span>`:a`<span class="id">${e}</span>`}
                ${r?a`<small>${s("rules.form.unknown")}</small>`:t?a`<small>${y("rules.form.count",t.count)}</small>`:l}
                <button
                  aria-label=${s("rules.form.remove",{id:e})}
                  @click=${()=>this.emit(this.ids.filter(i=>i!==e))}
                >
                  ×
                </button>
              </span>`})}
          </div>`:l}
      <input
        aria-label=${this.label}
        placeholder=${s("rules.form.search")}
        .value=${this.query}
        @input=${this.type}
        @keydown=${this.key}
        autocomplete="off"
      />
      ${this.offered.length>0?a`<ul>
            ${this.offered.map(e=>a`<li>
                  <button @click=${()=>this.add(e)}>
                    ${e.name||e.id} ${e.name?a`<span class="id">${e.id}</span>`:l}
                    · ${y("rules.form.count",e.count)}
                  </button>
                </li>`)}
          </ul>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
    `}};customElements.define("airlock-name-picker",ft);var mt={entities:"rules.form.list.entities",domains:"rules.form.list.domains",devices:"rules.form.list.devices",areas:"rules.form.list.areas",floors:"rules.form.list.floors",labels:"rules.form.list.labels",device_classes:"rules.form.list.device_classes",integrations:"rules.form.list.integrations",entity_categories:"rules.form.list.entity_categories"},vt=class extends g{static properties={rule:{attribute:!1},classes:{attribute:!1},clients:{attribute:!1},adding:{state:!0},confirmRemove:{state:!0}};constructor(){super(),this.rule=void 0,this.classes=[],this.clients=[],this.adding={subject:[],except:[]},this.confirmRemove=!1}static styles=p`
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
    input[type="text"],
    select {
      font: inherit;
      padding: 6px 8px;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      box-sizing: border-box;
    }
    input[type="text"] {
      width: 100%;
    }
    .seg {
      display: inline-flex;
      flex-wrap: wrap;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      overflow: hidden;
    }
    .seg button {
      border: 0;
      border-right: 1px solid var(--divider-color);
      background: var(--card-background-color);
      color: var(--primary-text-color);
      padding: 6px 12px;
      min-height: 36px;
      font: inherit;
      cursor: pointer;
    }
    .seg button:last-child {
      border-right: 0;
    }
    .seg button[aria-pressed="true"] {
      background: var(--secondary-background-color);
      font-weight: var(--ha-font-weight-medium, 500);
    }
    .seg button:disabled {
      color: var(--disabled-text-color, #9e9e9e);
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
  `;willUpdate(e){e.has("rule")&&(this.adding={subject:[],except:[]},this.confirmRemove=!1)}edited(){this.requestUpdate(),this.dispatchEvent(new CustomEvent("rule-edit"))}render(){let e=this.rule;if(!e)return a`<p class="note">${s("rules.form.none")}</p>`;let t=Pr(e);return t.length>0?a`<p class="stop">${s("rules.form.malformed",{fields:t.join(", ")})}</p>`:a`
      <fieldset>
        <label class="title" for="name">${s("rules.form.name")}</label>
        <input
          id="name"
          type="text"
          .value=${_(e,"name")}
          @input=${r=>{e.name=r.target.value,this.edited()}}
        />
        <div class="note">${s("rules.form.id")} <span class="id">${_(e,"id")}</span></div>
      </fieldset>
      <fieldset>
        <label class="checks">
          <input
            type="checkbox"
            .checked=${e.enabled===!0}
            @change=${r=>{e.enabled=r.target.checked,this.edited()}}
          />
          ${s("rules.form.enabled")}
        </label>
      </fieldset>
      ${this.renderWhom(e)} ${this.renderSelector(e,"subject")} ${this.renderSelector(e,"except")}
      ${this.renderClasses(e)} ${this.renderEffect(e)}
      <button
        class="stop"
        @click=${()=>{if(!this.confirmRemove){this.confirmRemove=!0;return}this.confirmRemove=!1,this.dispatchEvent(new CustomEvent("rule-remove"))}}
      >
        ${this.confirmRemove?s("rules.form.remove_confirm"):s("rules.form.remove_rule")}
      </button>
    `}renderWhom(e){let t=He(e),r=[...new Set(this.clients.map(o=>o.profile))],i=[...new Map(this.clients.map(o=>[o.id,o.name])).entries()];return a`<fieldset>
      <legend>${s("rules.form.whom")}</legend>
      <div class="seg" role="group">
        <button aria-pressed=${t.kind==="every"} @click=${()=>this.setWhom({kind:"every"})}>
          ${s("rules.form.whom.every")}
        </button>
        <button
          aria-pressed=${t.kind==="profile"}
          @click=${()=>this.setWhom({kind:"profile",profile:t.kind==="profile"?t.profile:r[0]??"local"})}
        >
          ${s("rules.form.whom.profile")}
        </button>
        <button
          aria-pressed=${t.kind==="client"}
          @click=${()=>this.setWhom({kind:"client",client:t.kind==="client"?t.client:i[0]?.[0]??""})}
        >
          ${s("rules.form.whom.client")}
        </button>
      </div>
      ${t.kind==="profile"?a`<div>
            <select
              aria-label=${s("rules.form.whom.profile")}
              @change=${o=>this.setWhom({kind:"profile",profile:o.target.value})}
            >
              ${[...new Set([t.profile,...r])].map(o=>a`<option value=${o} ?selected=${o===t.profile}>${o}</option>`)}
            </select>
          </div>`:l}
      ${t.kind==="client"?a`<div>
            <select
              aria-label=${s("rules.form.whom.client")}
              @change=${o=>this.setWhom({kind:"client",client:o.target.value})}
            >
              ${(i.some(([o])=>o===t.client)?i:[[t.client,t.client],...i]).map(([o,c])=>a`<option value=${o} ?selected=${o===t.client}>${c||o}</option>`)}
            </select>
          </div>`:l}
    </fieldset>`}setWhom(e){this.rule&&(jr(this.rule,e),this.edited())}renderSelector(e,t){let r=he.filter(c=>pe(e,t,c).length>0||this.adding[t].includes(c)),i=he.filter(c=>!r.includes(c)),o=je(e,t);return a`<fieldset>
      <legend>${t==="subject"?s("rules.form.subject"):s("rules.form.except")}</legend>
      <label class="checks">
        <input
          type="checkbox"
          .checked=${o}
          @change=${c=>{Dr(e,t,c.target.checked),this.edited()}}
        />
        ${s("rules.form.all")}
      </label>
      ${ue(r,c=>c,c=>a`<div class="list">
          <label class="title">${s(mt[c])}</label>
          <airlock-name-picker
            .kind=${c}
            .ids=${pe(e,t,c)}
            .label=${s(mt[c])}
            @ids-change=${d=>{Nr(e,t,c,d.detail),this.edited()}}
          ></airlock-name-picker>
        </div>`)}
      ${i.length>0?a`<select
            aria-label=${t==="subject"?s("rules.form.add_condition"):s("rules.form.add_exception")}
            @change=${c=>{let d=c.target,u=d.value;d.value="",u&&(this.adding={...this.adding,[t]:[...this.adding[t],u]})}}
          >
            <option value="">
              ${t==="subject"?s("rules.form.add_condition"):s("rules.form.add_exception")}
            </option>
            ${i.map(c=>a`<option value=${c}>${s(mt[c])}</option>`)}
          </select>`:l}
    </fieldset>`}renderClasses(e){let t=Y(e),r=[...this.classes.map(i=>i.class),...t.filter(i=>!this.classes.some(o=>o.class===i))];return a`<fieldset>
      <legend>${s("rules.form.classes")}</legend>
      <div class="checks">
        ${r.map(i=>a`<label>
            <input
              type="checkbox"
              .checked=${t.includes(i)}
              @change=${o=>{let c=o.target.checked;Hr(e,c?[...t,i]:t.filter(d=>d!==i)),this.edited()}}
            />
            ${E(i)}
          </label>`)}
      </div>
    </fieldset>`}renderEffect(e){let t=_(e,"effect"),r=Y(e),i=o=>r.every(c=>this.classes.find(d=>d.class===c)?.effects.includes(o)??!0);return a`<fieldset>
      <legend>${s("rules.form.effect")}</legend>
      <div class="seg" role="group">
        ${Ne.map(o=>a`<button
            aria-pressed=${t===o}
            title=${i(o)?"":s("rules.form.effect_refused")}
            @click=${()=>{e.effect=o,this.edited()}}
          >
            ${C(o)}${i(o)?"":" *"}
          </button>`)}
      </div>
      ${i(t)?l:a`<div class="note stop">${s("rules.form.effect_refused")}</div>`}
    </fieldset>`}};customElements.define("airlock-rule-form",vt);var bt="Read everything";function J(n){return n instanceof Error?n.message:String(n)}function Oe(n){let e=n.clients.client?s("rules.whom.client",{client:n.clients.client}):n.clients.profile?s("rules.whom.profile",{profile:n.clients.profile}):s("rules.whom.every"),t=s("rules.summary",{name:n.name||n.id,effect:C(n.effect),classes:n.classes.map(E).join(", "),whom:e});return n.enabled?t:s("rules.summary.off",{summary:t})}function Fr(n,e){let t=`preset.${n.id}.${e}`;return R(t)?s(t):n[e]}function _n(n){return`rules.form.list.${n}`}var wt=class extends g{static properties={set:{state:!0},draft:{state:!0},checked:{state:!0},checkedText:{state:!0},presets:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},confirm:{state:!0},busy:{state:!0},mode:{state:!0},selected:{state:!0},search:{state:!0},effectShown:{state:!0},classShown:{state:!0},changedOnly:{state:!0},offered:{state:!0},clients:{state:!0}};wasDraft=!1;constructor(){super(),this.set=void 0,this.draft="",this.checked=void 0,this.checkedText="",this.presets=[],this.error="",this.failure="",this.message="",this.confirm="",this.busy=!1,this.mode="form",this.selected="",this.search="",this.effectShown="",this.classShown="",this.changedOnly=!1,this.offered=[],this.clients=[]}static styles=p`
    ${at}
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
    .filters input {
      flex: 1 1 220px;
      max-width: 360px;
    }
    .filters input,
    .filters select {
      font: inherit;
      padding: 6px 8px;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      background: var(--card-background-color);
      color: var(--primary-text-color);
    }
    .check {
      display: inline-flex;
      gap: 6px;
      align-items: center;
    }
    .seg {
      display: inline-flex;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      overflow: hidden;
    }
    .seg button {
      border: 0;
      border-right: 1px solid var(--divider-color);
      border-radius: 0;
      margin: 0;
    }
    .seg button:last-child {
      border-right: 0;
    }
    .seg button[aria-pressed="true"] {
      background: var(--secondary-background-color);
      font-weight: var(--ha-font-weight-medium, 500);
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
    button.link {
      border: 0;
      background: none;
      padding: 0;
      color: var(--primary-color);
      font: inherit;
      font-weight: var(--ha-font-weight-medium, 500);
      cursor: pointer;
      text-align: left;
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      font-size: 12px;
      color: var(--secondary-text-color);
    }
    .draft {
      display: inline-block;
      border-radius: 999px;
      padding: 0 8px;
      font-size: 12px;
      background: color-mix(in srgb, var(--warning-color) 20%, transparent);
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
  `;connectedCallback(){super.connectedCallback(),this.load(!0),this.loadPresets(),this.loadForm()}async loadForm(){try{this.offered=await Tr(),this.clients=(await U()).clients}catch(e){this.error=J(e)}}updated(){let e=this.set!==void 0&&!this.set.broken&&this.draft!==this.set.text;e!==this.wasDraft&&(this.wasDraft=e,this.dispatchEvent(new CustomEvent("airlock-rules-draft",{detail:e,bubbles:!0,composed:!0})))}async load(e){try{let t=await Z();this.set=t,e&&(this.draft=t.text,this.checked=void 0,this.checkedText=""),this.error=""}catch(t){this.error=J(t)}}async loadPresets(){try{this.presets=(await fr()).presets}catch(e){this.error=J(e)}}edit(e){this.draft=e.target.value,this.confirm=""}async check(){if(this.busy||!this.set)return;this.busy=!0,this.confirm="";let e=this.draft;try{this.checked=await ur(this.set.hash,e),this.checkedText=e,this.failure="",this.message=""}catch(t){this.checked=void 0,this.failure=J(t)}finally{this.busy=!1}}applicable(){let e=this.checked;return e!==void 0&&e.valid&&!e.stale&&this.checkedText===this.draft}async apply(){let e=this.checked;if(!(this.busy||!this.set||!e||!e.shown||!this.applicable())){if(e.loosens&&this.confirm!=="apply"){this.confirm="apply";return}this.busy=!0,this.confirm="";try{let t=await hr(this.set.hash,this.checkedText,e.shown);this.message=y("rules.done.applied",t.count),this.failure="",this.changed(),await this.load(!0)}catch(t){this.checked=void 0,this.checkedText="",this.failure=J(t),await this.load(!1)}finally{this.busy=!1}}}async acceptOrReset(e){if(!(this.busy||!this.set)){if(this.confirm!==e){this.confirm=e;return}this.busy=!0,this.confirm="";try{e==="accept"?(await pr(this.set.hash),this.message=s("rules.done.accepted")):(await gr(),this.message=s("rules.done.reset",{name:bt})),this.failure="",this.changed()}catch(t){this.failure=J(t)}finally{this.busy=!1,await this.load(!0)}}}changed(){this.dispatchEvent(new CustomEvent("airlock-rules-changed",{bubbles:!0,composed:!0}))}addPreset(e){let t;try{t=JSON.parse(this.draft)}catch{this.failure=s("rules.preset.not_json");return}if(t===null||typeof t!="object"||!Array.isArray(t.rules)){this.failure=s("rules.preset.no_list");return}t.rules=[...t.rules,...e.rules],this.draft=JSON.stringify(t,null,2)+`
`,this.confirm="",this.failure="",this.message=s("rules.preset.added",{name:e.name})}render(){return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?a`<div class="done" role="status">${this.message}</div>`:l}
      ${this.set?this.set.broken?this.renderBroken(this.set):this.renderEditor(this.set):l}
    `}renderBroken(e){return a`
      <div class="alert" role="alert"><strong>${s("rules.broken.title")}</strong> ${e.broken}</div>
      ${e.acceptable?a`<p>${s("rules.broken.acceptable")}</p>
            <pre>${e.text}</pre>
            <button ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("accept")}}>
              ${this.confirm==="accept"?s("rules.button.accept_confirm"):s("rules.button.accept")}
            </button>`:e.text?a`<p>${s("rules.broken.unusable")}</p>
              <pre>${e.text}</pre>`:l}
      <button class="stop" ?disabled=${this.busy} @click=${()=>{this.acceptOrReset("reset")}}>
        ${this.confirm==="reset"?s("rules.button.reset_confirm",{name:bt}):s("rules.button.reset",{name:bt})}
      </button>
      ${this.confirm?a`<button @click=${()=>this.confirm=""}>${s("common.cancel")}</button>`:l}
    `}renderEditor(e){let t=this.draft!==e.text,r,i="";try{r=De(this.draft)}catch(c){i=J(c)}let o=this.mode==="form"&&r!==void 0;return a`
      <div class="toolbar">
        <p>${y("rules.in_force",e.count)}</p>
        <span class="grow"></span>
        <div class="seg" role="group" aria-label=${s("rules.mode.label")}>
          <button aria-pressed=${this.mode==="form"} @click=${()=>this.mode="form"}>${s("rules.mode.form")}</button>
          <button aria-pressed=${this.mode==="text"} @click=${()=>this.mode="text"}>${s("rules.mode.text")}</button>
        </div>
        ${r?a`<button @click=${()=>this.addRule()}>${s("rules.button.new")}</button>`:l}
      </div>
      ${this.mode==="form"&&i?a`<div class="alert" role="alert">${s("rules.form.unreadable",{error:i})}</div>`:l}
      ${o&&r?this.renderForm(e,r):this.renderText()}
      <div class="bar" role="region" aria-label=${s("rules.bar.label")}>
        ${t?a`<span class="draft">${s("rules.bar.draft")}</span>
              <span>${r?this.draftSummary(e,r):s("rules.bar.text_only")}</span>`:a`<span class="note">${s("rules.bar.none")}</span>`}
        <span class="grow"></span>
        <button ?disabled=${this.busy||!t} @click=${()=>{this.load(!0)}}>${s("rules.button.discard")}</button>
        <button ?disabled=${this.busy} @click=${()=>{this.check()}}>${s("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens?"stop":"primary"}
          ?disabled=${this.busy||!this.applicable()}
          @click=${()=>{this.apply()}}
        >
          ${this.confirm==="apply"?s("rules.button.apply_confirm"):s("rules.button.apply")}
        </button>
        ${this.confirm?a`<button @click=${()=>this.confirm=""}>${s("common.cancel")}</button>`:l}
      </div>
      <p class="note">
        ${s("rules.note.apply")}
        <code>${e.hash}</code>
      </p>
      ${this.checked?this.renderChecked(this.checked):l} ${this.renderPresets()}
    `}renderText(){return a`<label for="draft" class="note">${s("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>`}inForceRules(e){let t=new Map;try{for(let r of De(e.text).rules)t.set(_(r,"id"),JSON.stringify(r))}catch{}return t}draftSummary(e,t){let r=this.inForceRules(e),i=new Set(t.rules.map(d=>_(d,"id"))),o=0;for(let d of t.rules)r.get(_(d,"id"))!==JSON.stringify(d)&&o++;let c=[...r.keys()].filter(d=>!i.has(d)).length;return y("rules.bar.summary",o,{removed:c})}rewrite(e){this.draft=Lr(e)+`
`,this.confirm=""}addRule(){let e;try{e=De(this.draft)}catch{return}let t=Or(e,s("rules.form.new_name"));e.rules.push(t),this.rewrite(e),this.selected=_(t,"id"),this.mode="form"}renderForm(e,t){let r=this.inForceRules(e),i=this.search.trim().toLowerCase(),o=t.rules.filter(d=>i&&!JSON.stringify(d).toLowerCase().includes(i)||this.effectShown&&_(d,"effect")!==this.effectShown||this.classShown&&!Y(d).includes(this.classShown)?!1:!this.changedOnly||r.get(_(d,"id"))!==JSON.stringify(d)),c=t.rules.find(d=>_(d,"id")===this.selected);return a`
      <div class="filters">
        <input
          aria-label=${s("rules.filter.search")}
          placeholder=${s("rules.filter.search")}
          .value=${this.search}
          @input=${d=>this.search=d.target.value}
        />
        <select aria-label=${s("rules.filter.effect")} @change=${d=>this.effectShown=d.target.value}>
          <option value="">${s("rules.filter.effect_all")}</option>
          ${Ne.map(d=>a`<option value=${d} ?selected=${this.effectShown===d}>${C(d)}</option>`)}
        </select>
        <select aria-label=${s("rules.filter.class")} @change=${d=>this.classShown=d.target.value}>
          <option value="">${s("rules.filter.class_all")}</option>
          ${this.offered.map(d=>a`<option value=${d.class} ?selected=${this.classShown===d.class}>${E(d.class)}</option>`)}
        </select>
        <label class="check">
          <input type="checkbox" .checked=${this.changedOnly} @change=${d=>this.changedOnly=d.target.checked} />
          ${s("rules.filter.changed")}
        </label>
        <span class="note">${y("rules.filter.count",t.rules.length,{shown:o.length})}</span>
      </div>
      <div class="split">
        <div class="scroll table">
          <table>
            <thead>
              <tr>
                <th>${s("rules.column.on")}</th>
                <th>${s("rules.column.rule")}</th>
                <th>${s("rules.column.selects")}</th>
                <th>${s("rules.column.classes")}</th>
                <th>${s("rules.column.effect")}</th>
              </tr>
            </thead>
            <tbody>
              ${o.map(d=>this.renderRuleRow(d,r,t))}
            </tbody>
          </table>
        </div>
        <div class="form">
          <airlock-rule-form
            .rule=${c}
            .classes=${this.offered}
            .clients=${this.clients}
            @rule-edit=${()=>this.rewrite(t)}
            @rule-remove=${()=>{t.rules=t.rules.filter(d=>d!==c),this.selected="",this.rewrite(t)}}
          ></airlock-rule-form>
        </div>
      </div>
    `}renderRuleRow(e,t,r){let i=_(e,"id"),o=t.get(i),c=o===void 0?s("rules.mark.added"):o!==JSON.stringify(e)?s("rules.mark.changed"):"",d=He(e),u=d.kind==="client"?s("rules.whom.client",{client:this.clients.find(h=>h.id===d.client)?.name||d.client}):d.kind==="profile"?s("rules.whom.profile",{profile:d.profile}):s("rules.whom.every"),m=h=>{let v=je(e,h)?[s("rules.form.all")]:[];for(let f of he){let w=pe(e,h,f);w.length>0&&v.push(`${s(_n(f))}: ${w.join(", ")}`)}return v.join(" · ")},b=m("except");return a`<tr class=${i===this.selected?"selected":e.enabled===!0?"":"off"} title=${i}>
      <td>
        <input
          type="checkbox"
          aria-label=${s("rules.column.on")}
          .checked=${e.enabled===!0}
          @change=${h=>{e.enabled=h.target.checked,this.rewrite(r)}}
        />
      </td>
      <td>
        <button class="link" @click=${()=>this.selected=i}>${_(e,"name")||i}</button>
        ${c?a`<span class="draft">${c}</span>`:l}
        <div class="id">${u}</div>
      </td>
      <td>${m("subject")||"—"}${b?a`<div class="note">${s("rules.column.except",{except:b})}</div>`:l}</td>
      <td>${Y(e).map(E).join(", ")}</td>
      <td>${de(_(e,"effect"))}</td>
    </tr>`}renderChecked(e){if(!e.valid)return a`<div class="alert" role="alert">${s("rules.invalid",{error:e.error??""})}</div>`;let t=e.rules,r=t.added.length+t.removed.length+t.changed.length===0;return a`
      <h3>${s("rules.checked.heading")}</h3>
      ${this.checkedText!==this.draft?a`<div class="alert" role="alert">${s("rules.checked.edited")}</div>`:l}
      ${e.stale?a`<div class="alert" role="alert">
            ${s("rules.checked.stale")}
          </div>`:l}
      ${e.loosens?a`<p class="loosens">${s("rules.checked.loosens")}</p>`:l}
      ${r?a`<p>${s("rules.checked.none")}</p>`:l}
      ${t.added.length?a`<p>${s("rules.checked.added")}</p>
            <ul>
              ${t.added.map(i=>this.renderLine(Oe(i.rule),i.loosens))}
            </ul>`:l}
      ${t.removed.length?a`<p>${s("rules.checked.removed")}</p>
            <ul>
              ${t.removed.map(i=>this.renderLine(Oe(i.rule),i.loosens))}
            </ul>`:l}
      ${t.changed.length?a`<p>${s("rules.checked.changed")}</p>
            <ul>
              ${t.changed.map(i=>this.renderLine(`${Oe(i.before)} → ${Oe(i.after)}`,i.loosens))}
            </ul>`:l}
      ${this.renderEffects(e)} ${this.renderWritten(e)}
    `}renderWritten(e){return e.written_unread?a`<p class="note">${s("rules.written.unread",{reason:e.written_unread})}</p>`:e.written.length===0?a`<p class="note">${s("rules.written.none")}</p>`:a`<p>${s("rules.written.some")}</p>
      <ul>
        ${e.written.map(t=>this.renderWrittenLine(t))}
      </ul>`}renderWrittenLine(e){let t=e.object||e.key||"",r=e.state==="flagged"?"loosens":"";return e.state==="undecided"?a`<li>
        ${s("written.title",{kind:k(e.kind),what:t})}:
        ${s("rules.written.undecided",{reason:e.reason??""})}
        ${e.place?a`<br /><small>${s("written.at",{place:e.place})}</small>`:l}
        <br /><small>${e.client_name?`${e.client_name} (${e.client})`:e.client}</small>
      </li>`:a`<li>
      ${s("written.title",{kind:k(e.kind),what:t})}: ${s(`rules.written.state.${e.from}`)} →
      <span class=${r}>${s(`rules.written.state.${e.state}`)}</span>
      ${e.rules.length>0?a`<br /><small>${s("rules.written.rules",{rules:e.rules.join(", ")})}</small>`:l}
      ${e.place?a`<br /><small>${s("written.at",{place:e.place})}</small>`:l}
      ${e.reason?a`<br /><small>${e.reason}</small>`:l}
      <br /><small>${e.client_name?`${e.client_name} (${e.client})`:e.client}</small>
    </li>`}renderLine(e,t){return a`<li>${e}${t?a` <span class="loosens">${s("rules.checked.line_loosens")}</span>`:l}</li>`}renderEffects(e){return e.unread?a`<p class="note">${s("rules.effects.unread",{reason:e.unread})}</p>`:e.effects.length===0?a`<p class="note">${s("rules.effects.none")}</p>`:a`<p>${s("rules.effects.some")}</p>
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
      <p class="note">${s("rules.effects.note")}</p>`}renderEffect(e){let t=e.count-e.examples.length;return a`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${E(e.class)}</td>
      <td>${C(e.from)}</td>
      <td class=${e.loosens?"loosens":""}>${C(e.to)}</td>
      <td>
        ${t>0?s("rules.effects.more",{count:e.count,examples:e.examples.join(", "),more:t}):`${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`}renderPresets(){return this.presets.length===0?l:a`<h3>${s("rules.presets.heading")}</h3>
      <p class="note">${s("rules.presets.note")}</p>
      ${this.presets.map(e=>a`<p>
            <strong>${Fr(e,"name")}</strong>: ${Fr(e,"description")}<br />
            <button ?disabled=${this.busy} @click=${()=>this.addPreset(e)}>${s("rules.presets.add")}</button>
          </p>`)}`}};customElements.define("airlock-rules",wt);var Wr={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function xn(n){let e={};if(typeof n=="object"&&n!==null){let t=n,r=Array.isArray(t.required)?t.required.filter(i=>typeof i=="string"):[];for(let i of r){let o=t.properties?.[i]?.type;e[i]=typeof o=="string"&&o in Wr?Wr[o]:null}}return JSON.stringify(e,null,2)}var yt=class extends g{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[Re,p`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([Ae(),sr()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=r.tools??[],this.client=this.clients[0]?.id??"";let i=this.tools[0];i!==void 0&&this.selectTool(i),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=xn(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,r=this.tools?.find(i=>i.name===t);r!==void 0&&this.selectTool(r)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let r;try{r=JSON.parse(this.args)}catch{this.error=s("what_if.not_json");return}this.loading=!0;try{let i=await ir(this.client,this.tool,r);if(t!==this.request)return;this.answer=i,this.error=""}catch(i){t===this.request&&this.fail(i)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?a`<p>${s("what_if.no_client")}</p>`:a`
      <p>${s("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${s("common.label.application")}
            <select @change=${this.onClient}>
              ${this.clients.map(e=>a`<option value=${e.id} ?selected=${e.id===this.client}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >${s("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(e=>a`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >${s("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">${s("what_if.button.foresee")}</button>
      </form>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?a`<p>${s("what_if.asking")}</p>`:l} ${this.answer?this.renderAnswer(this.answer):l}
    `}renderAnswer(e){let t;return e.refusal?t=s("what_if.outcome.refused"):e.filtered?t=s("what_if.outcome.filtered"):e.needs_approval?t=s("what_if.outcome.approval"):t=s("what_if.outcome.runs"),a`<dl>
      ${e.halted?a`<dt>${s("what_if.label.kill_switch")}</dt>
            <dd class="halted">${s("what_if.halted")}</dd>`:l}
      <dt>${s("what_if.label.decision")}</dt>
      <dd>${Q(e)}</dd>
      <dt>${s("what_if.label.outcome")}</dt>
      <dd>${t}</dd>
      ${e.refusal?a`<dt>${s("what_if.label.record")}</dt>
            <dd><code>${e.refusal}</code></dd>`:l}
      ${e.object?a`<dt>${s("what_if.label.changes")}</dt>
            <dd><code>${e.object}</code></dd>`:l}
      <dt>${s("common.label.tool")}</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class?E(e.tool.class):"—"})</dd>
      <dt>${s("common.label.profile")}</dt>
      <dd>${e.client.profile}</dd>
      <dt>${s("common.label.rules")}</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",yt);var qr=p`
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
`,Ir=p`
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
`;var $t=["overview","approvals","activity","rules","access","applications","settings"],Ur={activity:["audit","changes","written"],access:["in-force","what-if"]};function An(){let[n]=G(),[e="",t=""]=n.split("/"),r=$t.includes(e)?e:"overview",i=Ur[r],o=i===void 0?"":i.includes(t)?t:i[0]??"";return{area:r,tab:o}}var Sn=1e4,kt=class extends g{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0},language:{state:!0},languageFailure:{state:!0},revision:{state:!0},flagged:{state:!0},waiting:{state:!0},draft:{state:!0},area:{state:!0},tab:{state:!0}};visited=new Set;timer;onHash=()=>this.follow();constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1,this.language=void 0,this.languageFailure="",this.revision=0,this.flagged=0,this.waiting=0,this.draft=!1,this.area="overview",this.tab=""}static styles=[qr,p`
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
        color: #ffffff;
        font-size: var(--ha-font-size-s);
        text-align: center;
      }
      .badge.warn {
        background: var(--error-color);
      }
      .badge.draft {
        background: var(--warning-color);
        color: #141414;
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
      .tabs {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-1);
        border-bottom: 1px solid var(--divider-color);
      }
      .tabs a {
        padding: var(--ha-space-2) var(--ha-space-3);
        color: var(--secondary-text-color);
        text-decoration: none;
        border-bottom: 2px solid transparent;
      }
      .tabs a[aria-current="page"] {
        color: var(--primary-color);
        border-bottom-color: var(--primary-color);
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
      .alert a {
        color: var(--primary-color);
      }
    `];connectedCallback(){super.connectedCallback(),window.addEventListener("hashchange",this.onHash),this.follow(),this.load(),this.loadLanguage(),this.loadCounts(),this.timer=window.setInterval(()=>{this.loadWaiting()},Sn)}disconnectedCallback(){super.disconnectedCallback(),window.removeEventListener("hashchange",this.onHash),window.clearInterval(this.timer),this.timer=void 0}follow(){let{area:e,tab:t}=An(),[r,i]=G(),o=t===""?e:`${e}/${t}`;r!==o&&history.replaceState(null,"",`#/${o}${i?`?${i}`:""}`),this.area=e,this.tab=t,this.visited.add(e),t!==""&&this.visited.add(`${e}/${t}`)}async loadLanguage(){try{this.language=(await Yt()).language,this.languageFailure=""}catch(e){this.languageFailure=e instanceof Error?e.message:String(e)}}async setLanguage(e){try{await er(e.value),location.reload()}catch(t){e.value=this.language??"",this.languageFailure=t instanceof Error?t.message:String(t)}}async load(){try{let e=this.status?.rules_hash;this.status=await Zt(),this.error="",e!==void 0&&e!==this.status.rules_hash&&this.loadFlagged()}catch(e){this.error=e instanceof Error?e.message:String(e)}}async loadCounts(){await Promise.all([this.loadWaiting(),this.loadFlagged()])}async loadWaiting(){try{this.waiting=((await K()).approvals??[]).length}catch{}}async loadFlagged(){try{this.flagged=(await V(new URLSearchParams({limit:"1"}))).flagged}catch{}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await Xt(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}render(){return a`${this.renderHeader()}
      <div
        class="layout"
        @airlock-rules-changed=${()=>{this.load()}}
        @airlock-rules-draft=${e=>this.draft=e.detail}
        @airlock-changes-changed=${()=>this.revision++}
        @airlock-written-flagged=${e=>this.flagged=e.detail}
      >
        ${this.renderNav()}
        <main>
          <section>
            ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
            ${this.status?this.renderNotices(this.status):l}
            ${$t.map(e=>this.visited.has(e)?a`<div ?hidden=${e!==this.area}>${this.renderArea(e)}</div>`:l)}
          </section>
        </main>
      </div>`}renderHeader(){let e=this.status;return a`<header>
      <span class="name">ha-airlock</span>
      ${e?a`${e.halted?a`<span class="halted">${s("app.state.halted")}</span>`:a`<span class="running">${s("app.state.running")}</span>`}
            <span class="spacer"></span>
            <span>${this.renderSwitch(e.halted)}</span>
            ${this.failure?a`<div class="alert" role="alert">${this.failure}</div>`:l}`:l}
    </header>`}renderNav(){let e={overview:"nav.overview",approvals:"nav.approvals",activity:"nav.activity",rules:"nav.rules",access:"nav.access",applications:"nav.applications",settings:"nav.settings"},t=r=>r==="approvals"&&this.waiting>0?a`<span class="badge warn">${this.waiting}</span>`:r==="activity"&&this.flagged>0?a`<span class="badge warn" title=${s("written.flagged_count",{count:this.flagged})}>${this.flagged}</span>`:r==="rules"&&this.draft?a`<span class="badge draft">${s("nav.badge.draft")}</span>`:l;return a`<nav aria-label=${s("nav.label")}>
      ${$t.map(r=>a`<a href="#/${r}" aria-current=${r===this.area?"page":"false"}>${s(e[r])}${t(r)}</a>`)}
    </nav>`}renderNotices(e){return a`${e.notices.map(t=>a`<div class="alert" role="alert">${Vt(t)}</div>`)}
    ${this.flagged>0?a`<div class="alert" role="alert">
          ${y("app.notice.flagged",this.flagged)}
          <a href="#/activity/written?state=flagged">${s("app.notice.flagged_link")}</a>
        </div>`:l}`}tabbed(e,t,r){let i=Ur[e]??[];return a`<div class="tabs">
        ${i.map(o=>a`<a href="#/${e}/${o}" aria-current=${this.area===e&&o===this.tab?"page":"false"}
              >${s(t[o])}${e==="activity"&&o==="written"&&this.flagged>0?a` <span class="badge warn">${this.flagged}</span>`:l}</a
            >`)}
      </div>
      ${i.map(o=>this.visited.has(`${e}/${o}`)?a`<div ?hidden=${o!==this.tab}>${r(o)}</div>`:l)}`}renderArea(e){switch(e){case"overview":return a`<h2>${s("nav.overview")}</h2>
          <airlock-overview .active=${this.area==="overview"}></airlock-overview>`;case"approvals":return a`<h2>${s("app.card.approvals")}</h2>
          <airlock-card><airlock-approvals></airlock-approvals></airlock-card>`;case"activity":return a`<h2>${s("nav.activity")}</h2>
          ${this.tabbed(e,{audit:"app.card.audit",changes:"app.card.changes",written:"app.card.written"},t=>{switch(t){case"audit":return a`<airlock-card><airlock-audit></airlock-audit></airlock-card>`;case"changes":return a`<airlock-card><airlock-changes .revision=${this.revision}></airlock-changes></airlock-card>`;default:return a`<airlock-card
                  ><airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}></airlock-written
                ></airlock-card>`}})}`;case"rules":return a`<h2>${s("nav.rules")}</h2>
          <airlock-card><airlock-rules></airlock-rules></airlock-card>`;case"access":return a`<h2>${s("nav.access")}</h2>
          ${this.tabbed(e,{"in-force":"app.card.in_force","what-if":"app.card.what_if"},t=>t==="in-force"?a`<airlock-card><airlock-in-force></airlock-in-force></airlock-card>`:a`<airlock-card><airlock-what-if></airlock-what-if></airlock-card>`)}`;case"applications":return a`<h2>${s("app.card.clients")}</h2>
          <airlock-card><airlock-clients></airlock-clients></airlock-card>`;case"settings":return a`<h2>${s("nav.settings")}</h2>
          ${this.status?this.renderStatus(this.status):l}`}}renderStatus(e){return a`<airlock-card header="ha-airlock">
      <dl>
        <dt>${s("app.label.state")}</dt>
        <dd>
          ${e.halted?a`<span class="halted">${s("app.state.halted")}</span>`:a`<span class="running">${s("app.state.running")}</span>`}
        </dd>
        <dt>${s("app.label.version")}</dt>
        <dd>${e.version}</dd>
        <dt>${s("app.label.rules_checksum")}</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?a`<dt>${s("app.label.rules_broken")}</dt>
              <dd class="halted">${e.rules_broken}</dd>`:l}
        <dt>${s("app.label.page")}</dt>
        <dd><code>${e.bundle_hash}</code></dd>
        <dt>${s("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
      </dl>
    </airlock-card>`}renderLanguage(){let e=[["",s("app.language.browser")],["en",s("app.language.en")],["de",s("app.language.de")]];return a`<select
        aria-label=${s("app.label.language")}
        ?disabled=${this.language===void 0}
        @change=${t=>{this.setLanguage(t.target)}}
      >
        ${e.map(([t,r])=>a`<option value=${t} ?selected=${this.language===t}>${r}</option>`)}
      </select>
      ${this.languageFailure?a`<div class="alert" role="alert">${this.languageFailure}</div>`:l}`}renderSwitch(e){return e?a`<button ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?s("app.button.release_confirm"):s("app.button.release")}
      </button>
      ${this.confirm?a`<button @click=${()=>this.confirm=!1}>${s("common.cancel")}</button>`:l}`:a`<button class="stop" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        ${s("app.button.halt")}
      </button>`}};customElements.define("airlock-app",kt);var Jr=Ir.styleSheet;Jr&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Jr]);document.body.append(document.createElement("airlock-app"));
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
