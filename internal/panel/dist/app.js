var O=globalThis,L=O.ShadowRoot&&(O.ShadyCSS===void 0||O.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,D=Symbol(),le=new WeakMap,C=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==D)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(L&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=le.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&le.set(t,e))}return e}toString(){return this.cssText}},de=i=>new C(typeof i=="string"?i:i+"",void 0,D),f=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,s,o)=>r+(n=>{if(n._$cssResult$===!0)return n.cssText;if(typeof n=="number")return n;throw Error("Value passed to 'css' function must be a 'css' function result: "+n+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(s)+i[o+1],i[0]);return new C(t,i,D)},ce=(i,e)=>{if(L)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),s=O.litNonce;s!==void 0&&r.setAttribute("nonce",s),r.textContent=t.cssText,i.appendChild(r)}},W=L?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return de(t)})(i):i;var{is:qe,defineProperty:Ie,getOwnPropertyDescriptor:je,getOwnPropertyNames:Fe,getOwnPropertySymbols:De,getPrototypeOf:We}=Object,U=globalThis,he=U.trustedTypes,Be=he?he.emptyScript:"",Je=U.reactiveElementPolyfillSupport,T=(i,e)=>i,B={toAttribute(i,e){switch(e){case Boolean:i=i?Be:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},ue=(i,e)=>!qe(i,e),pe={attribute:!0,type:String,converter:B,reflect:!1,useDefault:!1,hasChanged:ue};Symbol.metadata??=Symbol("metadata"),U.litPropertyMetadata??=new WeakMap;var v=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=pe){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),s=this.getPropertyDescriptor(e,r,t);s!==void 0&&Ie(this.prototype,e,s)}}static getPropertyDescriptor(e,t,r){let{get:s,set:o}=je(this.prototype,e)??{get(){return this[t]},set(n){this[t]=n}};return{get:s,set(n){let h=s?.call(this);o?.call(this,n),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??pe}static _$Ei(){if(this.hasOwnProperty(T("elementProperties")))return;let e=We(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(T("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(T("properties"))){let t=this.properties,r=[...Fe(t),...De(t)];for(let s of r)this.createProperty(s,t[s])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,s]of t)this.elementProperties.set(r,s)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let s=this._$Eu(t,r);s!==void 0&&this._$Eh.set(s,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let s of r)t.unshift(W(s))}else e!==void 0&&t.push(W(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return ce(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),s=this.constructor._$Eu(e,r);if(s!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:B).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(s):this.setAttribute(s,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,s=r._$Eh.get(e);if(s!==void 0&&this._$Em!==s){let o=r.getPropertyOptions(s),n=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:B;this._$Em=s;let h=n.fromAttribute(t,o.type);this[s]=h??this._$Ej?.get(s)??h,this._$Em=null}}requestUpdate(e,t,r,s=!1,o){if(e!==void 0){let n=this.constructor;if(s===!1&&(o=this[e]),r??=n.getPropertyOptions(e),!((r.hasChanged??ue)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(n._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:s,wrapped:o},n){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,n??t??this[e]),o!==!0||n!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),s===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[s,o]of this._$Ep)this[s]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[s,o]of r){let{wrapped:n}=o,h=this[s];n!==!0||this._$AL.has(s)||h===void 0||this.C(s,void 0,o,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};v.elementStyles=[],v.shadowRootOptions={mode:"open"},v[T("elementProperties")]=new Map,v[T("finalized")]=new Map,Je?.({ReactiveElement:v}),(U.reactiveElementVersions??=[]).push("2.1.2");var Q=globalThis,fe=i=>i,q=Q.trustedTypes,ge=q?q.createPolicy("lit-html",{createHTML:i=>i}):void 0,_e="$lit$",y=`lit$${Math.random().toFixed(9).slice(2)}$`,xe="?"+y,Ve=`<${xe}>`,x=document,R=()=>x.createComment(""),N=i=>i===null||typeof i!="object"&&typeof i!="function",Y=Array.isArray,Ke=i=>Y(i)||typeof i?.[Symbol.iterator]=="function",J=`[ 	
\f\r]`,P=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,me=/-->/g,ve=/>/g,b=RegExp(`>|${J}(?:([^\\s"'>=/]+)(${J}*=${J}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),$e=/'/g,ye=/"/g,we=/^(?:script|style|textarea|title)$/i,ee=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),a=ee(1),nt=ee(2),lt=ee(3),w=Symbol.for("lit-noChange"),l=Symbol.for("lit-nothing"),be=new WeakMap,_=x.createTreeWalker(x,129);function Ae(i,e){if(!Y(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return ge!==void 0?ge.createHTML(e):e}var Xe=(i,e)=>{let t=i.length-1,r=[],s,o=e===2?"<svg>":e===3?"<math>":"",n=P;for(let h=0;h<t;h++){let d=i[h],p,u,c=-1,m=0;for(;m<d.length&&(n.lastIndex=m,u=n.exec(d),u!==null);)m=n.lastIndex,n===P?u[1]==="!--"?n=me:u[1]!==void 0?n=ve:u[2]!==void 0?(we.test(u[2])&&(s=RegExp("</"+u[2],"g")),n=b):u[3]!==void 0&&(n=b):n===b?u[0]===">"?(n=s??P,c=-1):u[1]===void 0?c=-2:(c=n.lastIndex-u[2].length,p=u[1],n=u[3]===void 0?b:u[3]==='"'?ye:$e):n===ye||n===$e?n=b:n===me||n===ve?n=P:(n=b,s=void 0);let $=n===b&&i[h+1].startsWith("/>")?" ":"";o+=n===P?d+Ve:c>=0?(r.push(p),d.slice(0,c)+_e+d.slice(c)+y+$):d+y+(c===-2?h:$)}return[Ae(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},M=class i{constructor({strings:e,_$litType$:t},r){let s;this.parts=[];let o=0,n=0,h=e.length-1,d=this.parts,[p,u]=Xe(e,t);if(this.el=i.createElement(p,r),_.currentNode=this.el.content,t===2||t===3){let c=this.el.content.firstChild;c.replaceWith(...c.childNodes)}for(;(s=_.nextNode())!==null&&d.length<h;){if(s.nodeType===1){if(s.hasAttributes())for(let c of s.getAttributeNames())if(c.endsWith(_e)){let m=u[n++],$=s.getAttribute(c).split(y),H=/([.?@])?(.*)/.exec(m);d.push({type:1,index:o,name:H[2],strings:$,ctor:H[1]==="."?K:H[1]==="?"?X:H[1]==="@"?Z:k}),s.removeAttribute(c)}else c.startsWith(y)&&(d.push({type:6,index:o}),s.removeAttribute(c));if(we.test(s.tagName)){let c=s.textContent.split(y),m=c.length-1;if(m>0){s.textContent=q?q.emptyScript:"";for(let $=0;$<m;$++)s.append(c[$],R()),_.nextNode(),d.push({type:2,index:++o});s.append(c[m],R())}}}else if(s.nodeType===8)if(s.data===xe)d.push({type:2,index:o});else{let c=-1;for(;(c=s.data.indexOf(y,c+1))!==-1;)d.push({type:7,index:o}),c+=y.length-1}o++}}static createElement(e,t){let r=x.createElement("template");return r.innerHTML=e,r}};function A(i,e,t=i,r){if(e===w)return e;let s=r!==void 0?t._$Co?.[r]:t._$Cl,o=N(e)?void 0:e._$litDirective$;return s?.constructor!==o&&(s?._$AO?.(!1),o===void 0?s=void 0:(s=new o(i),s._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=s:t._$Cl=s),s!==void 0&&(e=A(i,s._$AS(i,e.values),s,r)),e}var V=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,s=(e?.creationScope??x).importNode(t,!0);_.currentNode=s;let o=_.nextNode(),n=0,h=0,d=r[0];for(;d!==void 0;){if(n===d.index){let p;d.type===2?p=new z(o,o.nextSibling,this,e):d.type===1?p=new d.ctor(o,d.name,d.strings,this,e):d.type===6&&(p=new G(o,this,e)),this._$AV.push(p),d=r[++h]}n!==d?.index&&(o=_.nextNode(),n++)}return _.currentNode=x,s}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},z=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,s){this.type=2,this._$AH=l,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=s,this._$Cv=s?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=A(this,e,t),N(e)?e===l||e==null||e===""?(this._$AH!==l&&this._$AR(),this._$AH=l):e!==this._$AH&&e!==w&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Ke(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==l&&N(this._$AH)?this._$AA.nextSibling.data=e:this.T(x.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,s=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=M.createElement(Ae(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===s)this._$AH.p(t);else{let o=new V(s,this),n=o.u(this.options);o.p(t),this.T(n),this._$AH=o}}_$AC(e){let t=be.get(e.strings);return t===void 0&&be.set(e.strings,t=new M(e)),t}k(e){Y(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,s=0;for(let o of e)s===t.length?t.push(r=new i(this.O(R()),this.O(R()),this,this.options)):r=t[s],r._$AI(o),s++;s<t.length&&(this._$AR(r&&r._$AB.nextSibling,s),t.length=s)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=fe(e).nextSibling;fe(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},k=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,s,o){this.type=1,this._$AH=l,this._$AN=void 0,this.element=e,this.name=t,this._$AM=s,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=l}_$AI(e,t=this,r,s){let o=this.strings,n=!1;if(o===void 0)e=A(this,e,t,0),n=!N(e)||e!==this._$AH&&e!==w,n&&(this._$AH=e);else{let h=e,d,p;for(e=o[0],d=0;d<o.length-1;d++)p=A(this,h[r+d],t,d),p===w&&(p=this._$AH[d]),n||=!N(p)||p!==this._$AH[d],p===l?e=l:e!==l&&(e+=(p??"")+o[d+1]),this._$AH[d]=p}n&&!s&&this.j(e)}j(e){e===l?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},K=class extends k{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===l?void 0:e}},X=class extends k{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==l)}},Z=class extends k{constructor(e,t,r,s,o){super(e,t,r,s,o),this.type=5}_$AI(e,t=this){if((e=A(this,e,t,0)??l)===w)return;let r=this._$AH,s=e===l&&r!==l||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==l&&(r===l||s);s&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},G=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){A(this,e)}};var Ze=Q.litHtmlPolyfillSupport;Ze?.(M,z),(Q.litHtmlVersions??=[]).push("3.3.3");var ke=(i,e,t)=>{let r=t?.renderBefore??e,s=r._$litPart$;if(s===void 0){let o=t?.renderBefore??null;r._$litPart$=s=new z(e.insertBefore(R(),o),o,void 0,t??{})}return s._$AI(i),s};var te=globalThis,g=class extends v{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=ke(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return w}};g._$litElement$=!0,g.finalized=!0,te.litElementHydrateSupport?.({LitElement:g});var Ge=te.litElementPolyfillSupport;Ge?.({LitElement:g});(te.litElementVersions??=[]).push("4.2.2");var Qe=document.querySelector('meta[name="airlock-token"]'),Se=Qe?.content??"",re=class extends Error{status;constructor(e,t){super(t),this.status=e}};function S(i){return Ee(i,{headers:{"X-Airlock-Token":Se,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function Ye(i,e){return Ee(i,{method:"POST",headers:{"X-Airlock-Token":Se,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function Ee(i,e){let t=await fetch(i,e);if(!t.ok){let r=`The server answered ${t.status}.`;try{let s=await t.json();typeof s.error=="string"&&s.error!==""&&(r=s.error)}catch{}throw new re(t.status,r)}return await t.json()}var Ce=()=>S("api/v1/status"),I=["read","control","configure:entity","configure:helper"],j=()=>S("api/v1/clients");function Te(i,e,t){let r=new URLSearchParams({client:i});return e!==""&&r.set("area",e),t!==""&&r.set("domain",t),S(`api/v1/in-force?${r.toString()}`)}function Pe(i,e){let t=new URLSearchParams({entity:i,client:e});return S(`api/v1/explain?${t.toString()}`)}var Re=()=>S("api/v1/tools");function Ne(i,e,t){return Ye("api/v1/what-if",{client:i,tool:e,arguments:t})}function Me(i){return S(i>0?`api/v1/audit?before=${i}`:"api/v1/audit")}var ze=400;function et(i){if(i==null)return"";let e=JSON.stringify(i),t=Array.from(e);return t.length>ze?`${t.slice(0,ze).join("")} …`:e}function tt(i){return i.replace("T"," ").replace(/(\.\d+)?Z$/,"")}var se=class extends g{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=f`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let r=await Me(e);if(t!==this.request)return;this.page=r,this.from=e,this.error=""}catch(r){t===this.request&&(this.error=r instanceof Error?r.message:String(r))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return a`
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${e?this.renderPage(e):l}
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
    `}renderRecord(e){let t=et(e.arguments),r=e.rules??[];return a`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap">${tt(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?a`<br /><small>by ${e.approver}</small>`:l}</td>
      <td>${e.tool??""}${t?a`<br /><code>${t}</code>`:l}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${e.omitted} omitted`:""}
        ${r.length>0?a`<br /><small>${r.join(", ")}</small>`:l}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?a`<br /><small>${e.duration_ms} ms</small>`:l}
      </td>
    </tr>`}};customElements.define("airlock-audit",se);var ie=class extends g{static properties={header:{}};constructor(){super(),this.header=""}static styles=f`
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",ie);var F=f`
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
`;function E(i){let e=i.effect==="allow"||i.effect==="ask"||i.effect==="deny",t=i.rules??[];return a`${i.effect?a`<span class="chip ${e?i.effect:""}">${i.effect}</span>`:l}${i.no_match?a`<span class="marker">no rule</span>`:l}${i.raised?a`<span class="marker">raised</span>`:l}
    ${i.stop?a`<span class="rules">stop: ${i.stop}</span>`:t.length>0?a`<span class="rules">${t.join(", ")}</span>`:l}`}var oe=class extends g{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[F,f`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await j();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let r=this.clients[0];r!==void 0&&(this.client=r.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await Te(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,r=this.client;this.explain=void 0;try{let s=await Pe(e,r);if(t!==this.request)return;this.explain=s,this.error=""}catch(s){t===this.request&&this.fail(s)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?a`<p>No MCP client is approved yet, so no rules apply to one.</p>`:a`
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
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?a`<p>Loading…</p>`:l}
      ${this.inForce?this.renderInForce(this.inForce):l}
      ${this.explain?this.renderExplain(this.explain):l}
    `}renderInForce(e){let t=e.rows??[],r=this.explain?.row.entity_id;return a`
      <dl class="meta">
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>Profile</dt>
        <dd>${e.client.profile}</dd>
        <dt>List tools</dt>
        <dd>${E(e.list_runs)}</dd>
      </dl>
      ${t.length===0?a`<p>No entity matches.</p>`:a`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>Entity</th>
                  <th>Area</th>
                  ${I.map(s=>a`<th>${s}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(s=>this.renderRow(s,s.entity_id===r))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return a`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||a`<span class="absent">—</span>`}</td>
      ${I.map(s=>{let o=e.classes[s];return a`<td>
          ${o?E(o):a`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,r=s=>(s??[]).length>0?(s??[]).join(", "):"—";return a`<section class="explain">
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
      ${I.map(s=>{let o=e.row.classes[s];if(o===void 0)return l;let n=e.matches[s]??[];return a`<h4>${s}: ${E(o)}</h4>
          ${n.length===0?a`<p class="absent">No rule matches.</p>`:a`<ul>
                ${n.map(h=>a`<li><code>${h.rule}</code>: ${h.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",oe);var He={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function rt(i){let e={};if(typeof i=="object"&&i!==null){let t=i,r=Array.isArray(t.required)?t.required.filter(s=>typeof s=="string"):[];for(let s of r){let o=t.properties?.[s]?.type;e[s]=typeof o=="string"&&o in He?He[o]:null}}return JSON.stringify(e,null,2)}var ae=class extends g{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[F,f`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([j(),Re()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=r.tools??[],this.client=this.clients[0]?.id??"";let s=this.tools[0];s!==void 0&&this.selectTool(s),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=rt(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,r=this.tools?.find(s=>s.name===t);r!==void 0&&this.selectTool(r)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let r;try{r=JSON.parse(this.args)}catch{this.error="The arguments are not JSON.";return}this.loading=!0;try{let s=await Ne(this.client,this.tool,r);if(t!==this.request)return;this.answer=s,this.error=""}catch(s){t===this.request&&this.fail(s)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?a`<p>No MCP client is approved yet, so no call can be foreseen.</p>`:a`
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
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?a`<p>Asking…</p>`:l} ${this.answer?this.renderAnswer(this.answer):l}
    `}renderAnswer(e){let t;return e.refusal?t="Refused before it runs.":e.filtered?t="Runs; the filter then decides each item, so the rules above say only that the list runs.":e.needs_approval?t="Waits for the owner's approval in this page.":t="Runs.",a`<dl>
      ${e.halted?a`<dt>Kill switch</dt>
            <dd class="halted">Engaged: the call is refused for that alone. Below is what it meets once released.</dd>`:l}
      <dt>Decision</dt>
      <dd>${E(e)}</dd>
      <dt>Outcome</dt>
      <dd>${t}</dd>
      ${e.refusal?a`<dt>Record</dt>
            <dd><code>${e.refusal}</code></dd>`:l}
      ${e.object?a`<dt>Changes</dt>
            <dd><code>${e.object}</code></dd>`:l}
      <dt>Tool</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>Profile</dt>
      <dd>${e.client.profile}</dd>
      <dt>Rules</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",ae);var Oe=f`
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
`,Le=f`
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
`;var ne=class extends g{static properties={status:{state:!0},error:{state:!0}};constructor(){super(),this.status=void 0,this.error=""}static styles=[Oe,f`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await Ce(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}render(){return a`<main>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card header="Rules in force"><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card header="What if"><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card header="Audit log"><airlock-audit></airlock-audit></airlock-card>
    </main>`}renderStatus(e){return a`<airlock-card header="ha-airlock">
      <dl>
        <dt>State</dt>
        <dd>
          ${e.halted?a`<span class="halted">Halted: every tool call is refused</span>`:a`<span class="running">Running</span>`}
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
    </airlock-card>`}};customElements.define("airlock-app",ne);var Ue=Le.styleSheet;Ue&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Ue]);document.body.append(document.createElement("airlock-app"));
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
