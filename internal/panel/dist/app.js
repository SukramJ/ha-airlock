var H=globalThis,U=H.ShadowRoot&&(H.ShadyCSS===void 0||H.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,F=Symbol(),ue=new WeakMap,S=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==F)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(U&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=ue.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&ue.set(t,e))}return e}toString(){return this.cssText}},ge=i=>new S(typeof i=="string"?i:i+"",void 0,F),p=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,s,a)=>r+(l=>{if(l._$cssResult$===!0)return l.cssText;if(typeof l=="number")return l;throw Error("Value passed to 'css' function must be a 'css' function result: "+l+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(s)+i[a+1],i[0]);return new S(t,i,F)},fe=(i,e)=>{if(U)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),s=H.litNonce;s!==void 0&&r.setAttribute("nonce",s),r.textContent=t.cssText,i.appendChild(r)}},B=U?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return ge(t)})(i):i;var{is:Ye,defineProperty:et,getOwnPropertyDescriptor:tt,getOwnPropertyNames:rt,getOwnPropertySymbols:it,getPrototypeOf:st}=Object,O=globalThis,me=O.trustedTypes,ot=me?me.emptyScript:"",at=O.reactiveElementPolyfillSupport,T=(i,e)=>i,V={toAttribute(i,e){switch(e){case Boolean:i=i?ot:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},be=(i,e)=>!Ye(i,e),ve={attribute:!0,type:String,converter:V,reflect:!1,useDefault:!1,hasChanged:be};Symbol.metadata??=Symbol("metadata"),O.litPropertyMetadata??=new WeakMap;var v=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=ve){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),s=this.getPropertyDescriptor(e,r,t);s!==void 0&&et(this.prototype,e,s)}}static getPropertyDescriptor(e,t,r){let{get:s,set:a}=tt(this.prototype,e)??{get(){return this[t]},set(l){this[t]=l}};return{get:s,set(l){let h=s?.call(this);a?.call(this,l),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??ve}static _$Ei(){if(this.hasOwnProperty(T("elementProperties")))return;let e=st(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(T("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(T("properties"))){let t=this.properties,r=[...rt(t),...it(t)];for(let s of r)this.createProperty(s,t[s])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,s]of t)this.elementProperties.set(r,s)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let s=this._$Eu(t,r);s!==void 0&&this._$Eh.set(s,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let s of r)t.unshift(B(s))}else e!==void 0&&t.push(B(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return fe(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),s=this.constructor._$Eu(e,r);if(s!==void 0&&r.reflect===!0){let a=(r.converter?.toAttribute!==void 0?r.converter:V).toAttribute(t,r.type);this._$Em=e,a==null?this.removeAttribute(s):this.setAttribute(s,a),this._$Em=null}}_$AK(e,t){let r=this.constructor,s=r._$Eh.get(e);if(s!==void 0&&this._$Em!==s){let a=r.getPropertyOptions(s),l=typeof a.converter=="function"?{fromAttribute:a.converter}:a.converter?.fromAttribute!==void 0?a.converter:V;this._$Em=s;let h=l.fromAttribute(t,a.type);this[s]=h??this._$Ej?.get(s)??h,this._$Em=null}}requestUpdate(e,t,r,s=!1,a){if(e!==void 0){let l=this.constructor;if(s===!1&&(a=this[e]),r??=l.getPropertyOptions(e),!((r.hasChanged??be)(a,t)||r.useDefault&&r.reflect&&a===this._$Ej?.get(e)&&!this.hasAttribute(l._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:s,wrapped:a},l){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,l??t??this[e]),a!==!0||l!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),s===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[s,a]of this._$Ep)this[s]=a;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[s,a]of r){let{wrapped:l}=a,h=this[s];l!==!0||this._$AL.has(s)||h===void 0||this.C(s,void 0,a,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};v.elementStyles=[],v.shadowRootOptions={mode:"open"},v[T("elementProperties")]=new Map,v[T("finalized")]=new Map,at?.({ReactiveElement:v}),(O.reactiveElementVersions??=[]).push("2.1.2");var Y=globalThis,$e=i=>i,W=Y.trustedTypes,ye=W?W.createPolicy("lit-html",{createHTML:i=>i}):void 0,Ce="$lit$",y=`lit$${Math.random().toFixed(9).slice(2)}$`,Ee="?"+y,nt=`<${Ee}>`,_=document,R=()=>_.createComment(""),M=i=>i===null||typeof i!="object"&&typeof i!="function",ee=Array.isArray,lt=i=>ee(i)||typeof i?.[Symbol.iterator]=="function",J=`[ 	
\f\r]`,P=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,we=/-->/g,xe=/>/g,w=RegExp(`>|${J}(?:([^\\s"'>=/]+)(${J}*=${J}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),_e=/'/g,ke=/"/g,Se=/^(?:script|style|textarea|title)$/i,te=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),o=te(1),Ct=te(2),Et=te(3),k=Symbol.for("lit-noChange"),n=Symbol.for("lit-nothing"),Ae=new WeakMap,x=_.createTreeWalker(_,129);function Te(i,e){if(!ee(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return ye!==void 0?ye.createHTML(e):e}var dt=(i,e)=>{let t=i.length-1,r=[],s,a=e===2?"<svg>":e===3?"<math>":"",l=P;for(let h=0;h<t;h++){let d=i[h],g,f,c=-1,m=0;for(;m<d.length&&(l.lastIndex=m,f=l.exec(d),f!==null);)m=l.lastIndex,l===P?f[1]==="!--"?l=we:f[1]!==void 0?l=xe:f[2]!==void 0?(Se.test(f[2])&&(s=RegExp("</"+f[2],"g")),l=w):f[3]!==void 0&&(l=w):l===w?f[0]===">"?(l=s??P,c=-1):f[1]===void 0?c=-2:(c=l.lastIndex-f[2].length,g=f[1],l=f[3]===void 0?w:f[3]==='"'?ke:_e):l===ke||l===_e?l=w:l===we||l===xe?l=P:(l=w,s=void 0);let $=l===w&&i[h+1].startsWith("/>")?" ":"";a+=l===P?d+nt:c>=0?(r.push(g),d.slice(0,c)+Ce+d.slice(c)+y+$):d+y+(c===-2?h:$)}return[Te(i,a+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},L=class i{constructor({strings:e,_$litType$:t},r){let s;this.parts=[];let a=0,l=0,h=e.length-1,d=this.parts,[g,f]=dt(e,t);if(this.el=i.createElement(g,r),x.currentNode=this.el.content,t===2||t===3){let c=this.el.content.firstChild;c.replaceWith(...c.childNodes)}for(;(s=x.nextNode())!==null&&d.length<h;){if(s.nodeType===1){if(s.hasAttributes())for(let c of s.getAttributeNames())if(c.endsWith(Ce)){let m=f[l++],$=s.getAttribute(c).split(y),q=/([.?@])?(.*)/.exec(m);d.push({type:1,index:a,name:q[2],strings:$,ctor:q[1]==="."?Z:q[1]==="?"?G:q[1]==="@"?X:C}),s.removeAttribute(c)}else c.startsWith(y)&&(d.push({type:6,index:a}),s.removeAttribute(c));if(Se.test(s.tagName)){let c=s.textContent.split(y),m=c.length-1;if(m>0){s.textContent=W?W.emptyScript:"";for(let $=0;$<m;$++)s.append(c[$],R()),x.nextNode(),d.push({type:2,index:++a});s.append(c[m],R())}}}else if(s.nodeType===8)if(s.data===Ee)d.push({type:2,index:a});else{let c=-1;for(;(c=s.data.indexOf(y,c+1))!==-1;)d.push({type:7,index:a}),c+=y.length-1}a++}}static createElement(e,t){let r=_.createElement("template");return r.innerHTML=e,r}};function A(i,e,t=i,r){if(e===k)return e;let s=r!==void 0?t._$Co?.[r]:t._$Cl,a=M(e)?void 0:e._$litDirective$;return s?.constructor!==a&&(s?._$AO?.(!1),a===void 0?s=void 0:(s=new a(i),s._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=s:t._$Cl=s),s!==void 0&&(e=A(i,s._$AS(i,e.values),s,r)),e}var K=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,s=(e?.creationScope??_).importNode(t,!0);x.currentNode=s;let a=x.nextNode(),l=0,h=0,d=r[0];for(;d!==void 0;){if(l===d.index){let g;d.type===2?g=new N(a,a.nextSibling,this,e):d.type===1?g=new d.ctor(a,d.name,d.strings,this,e):d.type===6&&(g=new Q(a,this,e)),this._$AV.push(g),d=r[++h]}l!==d?.index&&(a=x.nextNode(),l++)}return x.currentNode=_,s}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},N=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,s){this.type=2,this._$AH=n,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=s,this._$Cv=s?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=A(this,e,t),M(e)?e===n||e==null||e===""?(this._$AH!==n&&this._$AR(),this._$AH=n):e!==this._$AH&&e!==k&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):lt(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==n&&M(this._$AH)?this._$AA.nextSibling.data=e:this.T(_.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,s=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=L.createElement(Te(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===s)this._$AH.p(t);else{let a=new K(s,this),l=a.u(this.options);a.p(t),this.T(l),this._$AH=a}}_$AC(e){let t=Ae.get(e.strings);return t===void 0&&Ae.set(e.strings,t=new L(e)),t}k(e){ee(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,s=0;for(let a of e)s===t.length?t.push(r=new i(this.O(R()),this.O(R()),this,this.options)):r=t[s],r._$AI(a),s++;s<t.length&&(this._$AR(r&&r._$AB.nextSibling,s),t.length=s)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=$e(e).nextSibling;$e(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},C=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,s,a){this.type=1,this._$AH=n,this._$AN=void 0,this.element=e,this.name=t,this._$AM=s,this.options=a,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=n}_$AI(e,t=this,r,s){let a=this.strings,l=!1;if(a===void 0)e=A(this,e,t,0),l=!M(e)||e!==this._$AH&&e!==k,l&&(this._$AH=e);else{let h=e,d,g;for(e=a[0],d=0;d<a.length-1;d++)g=A(this,h[r+d],t,d),g===k&&(g=this._$AH[d]),l||=!M(g)||g!==this._$AH[d],g===n?e=n:e!==n&&(e+=(g??"")+a[d+1]),this._$AH[d]=g}l&&!s&&this.j(e)}j(e){e===n?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Z=class extends C{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===n?void 0:e}},G=class extends C{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==n)}},X=class extends C{constructor(e,t,r,s,a){super(e,t,r,s,a),this.type=5}_$AI(e,t=this){if((e=A(this,e,t,0)??n)===k)return;let r=this._$AH,s=e===n&&r!==n||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,a=e!==n&&(r===n||s);s&&this.element.removeEventListener(this.name,this,r),a&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Q=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){A(this,e)}};var ct=Y.litHtmlPolyfillSupport;ct?.(L,N),(Y.litHtmlVersions??=[]).push("3.3.3");var Pe=(i,e,t)=>{let r=t?.renderBefore??e,s=r._$litPart$;if(s===void 0){let a=t?.renderBefore??null;r._$litPart$=s=new N(e.insertBefore(R(),a),a,void 0,t??{})}return s._$AI(i),s};var re=globalThis,u=class extends v{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Pe(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return k}};u._$litElement$=!0,u.finalized=!0,re.litElementHydrateSupport?.({LitElement:u});var ht=re.litElementPolyfillSupport;ht?.({LitElement:u});(re.litElementVersions??=[]).push("4.2.2");var pt=document.querySelector('meta[name="airlock-token"]'),Re=pt?.content??"",ie=class extends Error{status;constructor(e,t){super(t),this.status=e}};function b(i){return Me(i,{headers:{"X-Airlock-Token":Re,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function z(i,e){return Me(i,{method:"POST",headers:{"X-Airlock-Token":Re,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function Me(i,e){let t=await fetch(i,e);if(!t.ok){let r=`The server answered ${t.status}.`;try{let s=await t.json();typeof s.error=="string"&&s.error!==""&&(r=s.error)}catch{}throw new ie(t.status,r)}return await t.json()}var Le=()=>b("api/v1/status"),I=["read","control","configure:entity","configure:helper"],se=()=>b("api/v1/clients");async function j(){let i=await se(),e=[];for(let t of i.clients??[])e.some(r=>r.id===t.id&&r.profile===t.profile)||e.push(t);return e.sort((t,r)=>t.id===r.id?t.profile.localeCompare(r.profile):t.id<r.id?-1:1),{clients:e}}var Ne=()=>b("api/v1/clients/waiting");function ze(i,e,t){return z("api/v1/clients/decide",{code:i,approve:e,profile:t})}function qe(i){return z("api/v1/clients/revoke",{grant:i})}function He(i,e,t){let r=new URLSearchParams({client:i});return e!==""&&r.set("area",e),t!==""&&r.set("domain",t),b(`api/v1/in-force?${r.toString()}`)}function Ue(i,e){let t=new URLSearchParams({entity:i,client:e});return b(`api/v1/explain?${t.toString()}`)}var Oe=()=>b("api/v1/tools");function We(i,e,t){return z("api/v1/what-if",{client:i,tool:e,arguments:t})}function Ie(i){return b(i>0?`api/v1/audit?before=${i}`:"api/v1/audit")}var je=()=>b("api/v1/changes");function De(i){return z("api/v1/changes/undo",{id:i})}var Fe=()=>b("api/v1/approvals");function Be(i,e){return z("api/v1/approvals/decide",{id:i,approve:e})}var ut=1e4;function gt(i){return i<60?`${i} s`:`${Math.floor(i/60)} min ${i%60} s`}function ft(i){return i.change?i.change.creation?"Creates":i.change.deletion?"Deletes":"Changes":""}var oe=class extends u{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},ut)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await Fe();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await Be(e,t),this.message=t?"Approved. The call runs when the application repeats it.":"Denied. The call does not run.",this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",await this.load()}}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:n}
      ${this.waiting?this.renderList(this.waiting):n}
    `}renderList(e){return e.length===0?o`<p>No call is waiting.</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return o`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(r=>o`<dt>Entity</dt>
              <dd>${r.id}${r.name?` — ${r.name}`:""}</dd>
              <dt>State now</dt>
              <dd>${r.known?r.state:"not known"}</dd>`)}
        ${t?o`<dt>${ft(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:n}
        <dt>Requested by</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>Tool</dt>
        <dd>${e.tool}</dd>
        <dt>Arguments</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>Waiting since</dt>
        <dd>${gt(e.waiting_seconds)}</dd>
      </dl>
      ${t?o`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>Field</th>
                    <th>${t.creation?"—":"Now"}</th>
                    <th>${t.deletion?"—":"After"}</th>
                  </tr>
                </thead>
                <tbody>
                  ${t.rows.map(r=>this.renderRow(r))}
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
    </section>`}renderRow(e){return o`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?o`<code>${e.before}</code>`:n}</td>
      <td>${e.in_after?o`<code>${e.after}</code>`:n}</td>
    </tr>`}};customElements.define("airlock-approvals",oe);var Ve=400;function mt(i){if(i==null)return"";let e=JSON.stringify(i),t=Array.from(e);return t.length>Ve?`${t.slice(0,Ve).join("")} …`:e}function vt(i){return i.replace("T"," ").replace(/(\.\d+)?Z$/,"")}var ae=class extends u{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let r=await Ie(e);if(t!==this.request)return;this.page=r,this.from=e,this.error=""}catch(r){t===this.request&&(this.error=r instanceof Error?r.message:String(r))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:n}
      ${e?this.renderPage(e):n}
    `}renderPage(e){return o`
      ${e.broken?o`<div class="alert" role="alert">
            <strong>The audit log is not intact.</strong> ${e.broken}. The records below are the ones before the
            break.
          </div>`:o`<p class="ok">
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
            ${e.records.length===0?o`<tr>
                  <td colspan="7">${this.from===0?"Nothing is recorded yet.":"No older record."}</td>
                </tr>`:e.records.map(t=>this.renderRecord(t))}
          </tbody>
        </table>
      </div>
    `}renderRecord(e){let t=mt(e.arguments),r=e.rules??[];return o`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap">${vt(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?o`<br /><small>by ${e.approver}</small>`:n}</td>
      <td>${e.tool??""}${t?o`<br /><code>${t}</code>`:n}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${e.omitted} omitted`:""}
        ${r.length>0?o`<br /><small>${r.join(", ")}</small>`:n}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?o`<br /><small>${e.duration_ms} ms</small>`:n}
      </td>
    </tr>`}};customElements.define("airlock-audit",ae);var ne=class extends u{static properties={header:{}};constructor(){super(),this.header=""}static styles=p`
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",ne);function Je(i){return i.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")}function bt(i){return i.change.creation?"Created":i.change.deletion?"Deleted":"Changed"}var le=class extends u{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await je();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await De(e),this.message="Undone. The object is as it was before the change.",this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:n}
      ${this.made?this.renderList(this.made):n}
    `}renderList(e){return e.length===0?o`<p>No configuration was changed through ha-airlock.</p>`:o`
      <p class="note">
        Times are UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo
        writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.
      </p>
      ${e.map(t=>this.renderChange(t))}
    `}renderChange(e){let t=e.change;return o`<section>
      <p>
        <strong>${bt(e)} ${t.kind}${t.object?` ${t.object}`:""}</strong>
        ${e.failed?o`<span class="warn">— not made: ${e.failed}</span>`:e.undone?o`— undone ${Je(e.undone.time)} <small>by ${e.undone.by}</small>`:n}
        <br /><small
          >${Je(e.time)} · ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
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
              ${t.rows.map(r=>this.renderRow(r))}
            </tbody>
          </table>
        </div>
      </details>
      ${e.undoable?o`<button ?disabled=${this.busy!==""} @click=${()=>{this.undo(e.id)}}>
            ${this.busy===e.id?"Undoing …":"Undo"}
          </button>`:n}
    </section>`}renderRow(e){return o`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?o`<code>${e.before}</code>`:n}</td>
      <td>${e.in_after?o`<code>${e.after}</code>`:n}</td>
    </tr>`}};customElements.define("airlock-changes",le);var $t=1e4;function Ke(i){return i.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")+" UTC"}function yt(i){return i<60?`${i} s`:`${Math.floor(i/60)} min ${i%60} s`}var de=class extends u{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},$t)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([Ne(),se()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=r.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let r=t?this.chosen[e]??"":"";this.press(e,async()=>(await ze(e,t,r),t?`Approved with the profile ${r}. The application continues on its own.`:"Denied. The application is told so."))}revoke(e){this.press(e,async()=>(await qe(e),"Access revoked. The application's tokens no longer work."))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:n}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:n}
      ${this.waiting?this.renderWaiting(this.waiting):n}
      ${this.approved?this.renderApproved(this.approved):n}
    `}renderWaiting(e){return o`<h3>Waiting for your approval</h3>
      ${e.length===0?o`<p>No application is waiting.</p>`:e.map(t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return o`<section>
      <div class="code">${e.code}</div>
      <dl>
        <dt>Application</dt>
        <dd>${e.name||e.client_id}</dd>
        <dt>Identified by</dt>
        <dd>${e.client_host}</dd>
        <dt>Answer goes to</dt>
        <dd>
          ${e.redirect_host}${e.loopback?o` <span class="warn"
                >— an address on the computer running the application. Any program on that computer can claim to
                be this application.</span
              >`:n}
        </dd>
        <dt>Waiting since</dt>
        <dd>${yt(e.waiting_seconds)}</dd>
      </dl>
      <p class="note">
        Approve only if you started this yourself just now and the code above is the one your browser shows.
      </p>
      <label
        >Profile
        <select @change=${r=>this.onProfile(e.code,r)}>
          <option value="" ?selected=${t===""}>choose …</option>
          ${this.profiles.map(r=>o`<option value=${r} ?selected=${r===t}>${r}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy!==""||t===""} @click=${()=>this.decide(e.code,!0)}>
        ${this.busy===e.code?"Sending …":"Approve"}
      </button>
      <button ?disabled=${this.busy!==""} @click=${()=>this.decide(e.code,!1)}>Deny</button>
    </section>`}renderApproved(e){return o`<h3>Approved</h3>
      ${e.length===0?o`<p>No application is approved.</p>`:e.map(t=>this.renderGrant(t))}`}renderGrant(e){return o`<section>
      <dl>
        <dt>Application</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>Profile</dt>
        <dd>${e.profile}</dd>
        <dt>Approved</dt>
        <dd>${Ke(e.created)}</dd>
        <dt>Last used</dt>
        <dd>${Ke(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?o`<p>Revoke this access? The application's tokens stop working at once.</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?"Sending …":"Revoke"}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>Cancel</button>`:o`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>Revoke access</button>`}
    </section>`}};customElements.define("airlock-clients",de);var D=p`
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
`;function E(i){let e=i.effect==="allow"||i.effect==="ask"||i.effect==="deny",t=i.rules??[];return o`${i.effect?o`<span class="chip ${e?i.effect:""}">${i.effect}</span>`:n}${i.no_match?o`<span class="marker">no rule</span>`:n}${i.raised?o`<span class="marker">raised</span>`:n}
    ${i.stop?o`<span class="rules">stop: ${i.stop}</span>`:t.length>0?o`<span class="rules">${t.join(", ")}</span>`:n}`}var ce=class extends u{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[D,p`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await j();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let r=this.clients[0];r!==void 0&&(this.client=r.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await He(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,r=this.client;this.explain=void 0;try{let s=await Ue(e,r);if(t!==this.request)return;this.explain=s,this.error=""}catch(s){t===this.request&&this.fail(s)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:n:this.clients.length===0?o`<p>No MCP client is approved yet, so no rules apply to one.</p>`:o`
      <form @submit=${this.onSubmit}>
        <label
          >Client
          <select @change=${this.onClient}>
            ${this.clients.map(e=>o`<option value=${e.id} ?selected=${e.id===this.client}>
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
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.loading?o`<p>Loading…</p>`:n}
      ${this.inForce?this.renderInForce(this.inForce):n}
      ${this.explain?this.renderExplain(this.explain):n}
    `}renderInForce(e){let t=e.rows??[],r=this.explain?.row.entity_id;return o`
      <dl class="meta">
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>Profile</dt>
        <dd>${e.client.profile}</dd>
        <dt>List tools</dt>
        <dd>${E(e.list_runs)}</dd>
      </dl>
      ${t.length===0?o`<p>No entity matches.</p>`:o`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>Entity</th>
                  <th>Area</th>
                  ${I.map(s=>o`<th>${s}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(s=>this.renderRow(s,s.entity_id===r))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return o`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||o`<span class="absent">—</span>`}</td>
      ${I.map(s=>{let a=e.classes[s];return o`<td>
          ${a?E(a):o`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,r=s=>(s??[]).length>0?(s??[]).join(", "):"—";return o`<section class="explain">
      <h3>${t.entity_id}</h3>
      <dl class="meta">
        <dt>In registry</dt>
        <dd>${t.in_registry?"yes":"no"}</dd>
        <dt>Devices</dt>
        <dd>${r(t.devices)}</dd>
        <dt>Area</dt>
        <dd>${t.area||"—"}</dd>
        <dt>Floor</dt>
        <dd>${t.floor||"—"}</dd>
        <dt>Labels</dt>
        <dd>${r(t.labels)}</dd>
        <dt>Device class</dt>
        <dd>${t.device_class||"—"}</dd>
        <dt>Integration</dt>
        <dd>${t.integration||"—"}</dd>
        <dt>Entity category</dt>
        <dd>${t.entity_category||"—"}</dd>
      </dl>
      ${I.map(s=>{let a=e.row.classes[s];if(a===void 0)return n;let l=e.matches[s]??[];return o`<h4>${s}: ${E(a)}</h4>
          ${l.length===0?o`<p class="absent">No rule matches.</p>`:o`<ul>
                ${l.map(h=>o`<li><code>${h.rule}</code>: ${h.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",ce);var Ze={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function wt(i){let e={};if(typeof i=="object"&&i!==null){let t=i,r=Array.isArray(t.required)?t.required.filter(s=>typeof s=="string"):[];for(let s of r){let a=t.properties?.[s]?.type;e[s]=typeof a=="string"&&a in Ze?Ze[a]:null}}return JSON.stringify(e,null,2)}var he=class extends u{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[D,p`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([j(),Oe()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=r.tools??[],this.client=this.clients[0]?.id??"";let s=this.tools[0];s!==void 0&&this.selectTool(s),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=wt(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,r=this.tools?.find(s=>s.name===t);r!==void 0&&this.selectTool(r)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let r;try{r=JSON.parse(this.args)}catch{this.error="The arguments are not JSON.";return}this.loading=!0;try{let s=await We(this.client,this.tool,r);if(t!==this.request)return;this.answer=s,this.error=""}catch(s){t===this.request&&this.fail(s)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:n:this.clients.length===0?o`<p>No MCP client is approved yet, so no call can be foreseen.</p>`:o`
      <p>
        What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now.
        Nothing runs, nothing is asked for and nothing is recorded.
      </p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >Client
            <select @change=${this.onClient}>
              ${this.clients.map(e=>o`<option value=${e.id} ?selected=${e.id===this.client}>
                    ${e.name||e.id} (${e.profile})
                  </option>`)}
            </select>
          </label>
          <label
            >Tool
            <select @change=${this.onTool}>
              ${this.tools.map(e=>o`<option value=${e.name} ?selected=${e.name===this.tool}>${e.name} (${e.tier})</option>`)}
            </select>
          </label>
        </div>
        <label
          >Arguments (JSON)
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">Foresee</button>
      </form>
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:n}
      ${this.loading?o`<p>Asking…</p>`:n} ${this.answer?this.renderAnswer(this.answer):n}
    `}renderAnswer(e){let t;return e.refusal?t="Refused before it runs.":e.filtered?t="Runs; the filter then decides each item, so the rules above say only that the list runs.":e.needs_approval?t="Waits for the owner's approval in this page.":t="Runs.",o`<dl>
      ${e.halted?o`<dt>Kill switch</dt>
            <dd class="halted">Engaged: the call is refused for that alone. Below is what it meets once released.</dd>`:n}
      <dt>Decision</dt>
      <dd>${E(e)}</dd>
      <dt>Outcome</dt>
      <dd>${t}</dd>
      ${e.refusal?o`<dt>Record</dt>
            <dd><code>${e.refusal}</code></dd>`:n}
      ${e.object?o`<dt>Changes</dt>
            <dd><code>${e.object}</code></dd>`:n}
      <dt>Tool</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>Profile</dt>
      <dd>${e.client.profile}</dd>
      <dt>Rules</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",he);var Ge=p`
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
`,Xe=p`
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
`;var pe=class extends u{static properties={status:{state:!0},error:{state:!0}};constructor(){super(),this.status=void 0,this.error=""}static styles=[Ge,p`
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
      .alert {
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
      }
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await Le(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}render(){return o`<main>
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card header="Waiting for your approval"><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card header="Applications"><airlock-clients></airlock-clients></airlock-card>
      <airlock-card header="Rules in force"><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card header="What if"><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card header="Configuration changes"><airlock-changes></airlock-changes></airlock-card>
      <airlock-card header="Audit log"><airlock-audit></airlock-audit></airlock-card>
    </main>`}renderStatus(e){return o`<airlock-card header="ha-airlock">
      <dl>
        <dt>State</dt>
        <dd>
          ${e.halted?o`<span class="halted">Halted: every tool call is refused</span>`:o`<span class="running">Running</span>`}
        </dd>
        <dt>Version</dt>
        <dd>${e.version}</dd>
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        ${e.rules_broken?o`<dt>Rules broken</dt>
              <dd class="halted">${e.rules_broken}</dd>`:null}
        <dt>Page</dt>
        <dd><code>${e.bundle_hash}</code></dd>
      </dl>
    </airlock-card>`}};customElements.define("airlock-app",pe);var Qe=Xe.styleSheet;Qe&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Qe]);document.body.append(document.createElement("airlock-app"));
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
*/
