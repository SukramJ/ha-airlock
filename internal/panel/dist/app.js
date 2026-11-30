var U=globalThis,H=U.ShadowRoot&&(U.ShadyCSS===void 0||U.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,F=Symbol(),se=new WeakMap,E=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==F)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(H&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=se.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&se.set(t,e))}return e}toString(){return this.cssText}},ie=i=>new E(typeof i=="string"?i:i+"",void 0,F),m=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,s,o)=>r+(n=>{if(n._$cssResult$===!0)return n.cssText;if(typeof n=="number")return n;throw Error("Value passed to 'css' function must be a 'css' function result: "+n+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(s)+i[o+1],i[0]);return new E(t,i,F)},oe=(i,e)=>{if(H)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),s=U.litNonce;s!==void 0&&r.setAttribute("nonce",s),r.textContent=t.cssText,i.appendChild(r)}},D=H?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return ie(t)})(i):i;var{is:ke,defineProperty:Pe,getOwnPropertyDescriptor:Re,getOwnPropertyNames:Te,getOwnPropertySymbols:Me,getPrototypeOf:Ne}=Object,O=globalThis,ne=O.trustedTypes,Ue=ne?ne.emptyScript:"",He=O.reactiveElementPolyfillSupport,C=(i,e)=>i,q={toAttribute(i,e){switch(e){case Boolean:i=i?Ue:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},le=(i,e)=>!ke(i,e),ae={attribute:!0,type:String,converter:q,reflect:!1,useDefault:!1,hasChanged:le};Symbol.metadata??=Symbol("metadata"),O.litPropertyMetadata??=new WeakMap;var $=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=ae){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),s=this.getPropertyDescriptor(e,r,t);s!==void 0&&Pe(this.prototype,e,s)}}static getPropertyDescriptor(e,t,r){let{get:s,set:o}=Re(this.prototype,e)??{get(){return this[t]},set(n){this[t]=n}};return{get:s,set(n){let h=s?.call(this);o?.call(this,n),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??ae}static _$Ei(){if(this.hasOwnProperty(C("elementProperties")))return;let e=Ne(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(C("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(C("properties"))){let t=this.properties,r=[...Te(t),...Me(t)];for(let s of r)this.createProperty(s,t[s])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,s]of t)this.elementProperties.set(r,s)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let s=this._$Eu(t,r);s!==void 0&&this._$Eh.set(s,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let s of r)t.unshift(D(s))}else e!==void 0&&t.push(D(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return oe(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),s=this.constructor._$Eu(e,r);if(s!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:q).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(s):this.setAttribute(s,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,s=r._$Eh.get(e);if(s!==void 0&&this._$Em!==s){let o=r.getPropertyOptions(s),n=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:q;this._$Em=s;let h=n.fromAttribute(t,o.type);this[s]=h??this._$Ej?.get(s)??h,this._$Em=null}}requestUpdate(e,t,r,s=!1,o){if(e!==void 0){let n=this.constructor;if(s===!1&&(o=this[e]),r??=n.getPropertyOptions(e),!((r.hasChanged??le)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(n._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:s,wrapped:o},n){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,n??t??this[e]),o!==!0||n!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),s===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[s,o]of this._$Ep)this[s]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[s,o]of r){let{wrapped:n}=o,h=this[s];n!==!0||this._$AL.has(s)||h===void 0||this.C(s,void 0,o,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};$.elementStyles=[],$.shadowRootOptions={mode:"open"},$[C("elementProperties")]=new Map,$[C("finalized")]=new Map,He?.({ReactiveElement:$}),(O.reactiveElementVersions??=[]).push("2.1.2");var X=globalThis,ce=i=>i,L=X.trustedTypes,de=L?L.createPolicy("lit-html",{createHTML:i=>i}):void 0,ge="$lit$",y=`lit$${Math.random().toFixed(9).slice(2)}$`,$e="?"+y,Oe=`<${$e}>`,x=document,P=()=>x.createComment(""),R=i=>i===null||typeof i!="object"&&typeof i!="function",Z=Array.isArray,Le=i=>Z(i)||typeof i?.[Symbol.iterator]=="function",j=`[ 	
\f\r]`,k=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,he=/-->/g,pe=/>/g,_=RegExp(`>|${j}(?:([^\\s"'>=/]+)(${j}*=${j}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),ue=/'/g,fe=/"/g,ve=/^(?:script|style|textarea|title)$/i,G=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),a=G(1),Ke=G(2),Je=G(3),A=Symbol.for("lit-noChange"),c=Symbol.for("lit-nothing"),me=new WeakMap,b=x.createTreeWalker(x,129);function ye(i,e){if(!Z(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return de!==void 0?de.createHTML(e):e}var ze=(i,e)=>{let t=i.length-1,r=[],s,o=e===2?"<svg>":e===3?"<math>":"",n=k;for(let h=0;h<t;h++){let l=i[h],p,u,d=-1,g=0;for(;g<l.length&&(n.lastIndex=g,u=n.exec(l),u!==null);)g=n.lastIndex,n===k?u[1]==="!--"?n=he:u[1]!==void 0?n=pe:u[2]!==void 0?(ve.test(u[2])&&(s=RegExp("</"+u[2],"g")),n=_):u[3]!==void 0&&(n=_):n===_?u[0]===">"?(n=s??k,d=-1):u[1]===void 0?d=-2:(d=n.lastIndex-u[2].length,p=u[1],n=u[3]===void 0?_:u[3]==='"'?fe:ue):n===fe||n===ue?n=_:n===he||n===pe?n=k:(n=_,s=void 0);let v=n===_&&i[h+1].startsWith("/>")?" ":"";o+=n===k?l+Oe:d>=0?(r.push(p),l.slice(0,d)+ge+l.slice(d)+y+v):l+y+(d===-2?h:v)}return[ye(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},T=class i{constructor({strings:e,_$litType$:t},r){let s;this.parts=[];let o=0,n=0,h=e.length-1,l=this.parts,[p,u]=ze(e,t);if(this.el=i.createElement(p,r),b.currentNode=this.el.content,t===2||t===3){let d=this.el.content.firstChild;d.replaceWith(...d.childNodes)}for(;(s=b.nextNode())!==null&&l.length<h;){if(s.nodeType===1){if(s.hasAttributes())for(let d of s.getAttributeNames())if(d.endsWith(ge)){let g=u[n++],v=s.getAttribute(d).split(y),N=/([.?@])?(.*)/.exec(g);l.push({type:1,index:o,name:N[2],strings:v,ctor:N[1]==="."?V:N[1]==="?"?W:N[1]==="@"?K:w}),s.removeAttribute(d)}else d.startsWith(y)&&(l.push({type:6,index:o}),s.removeAttribute(d));if(ve.test(s.tagName)){let d=s.textContent.split(y),g=d.length-1;if(g>0){s.textContent=L?L.emptyScript:"";for(let v=0;v<g;v++)s.append(d[v],P()),b.nextNode(),l.push({type:2,index:++o});s.append(d[g],P())}}}else if(s.nodeType===8)if(s.data===$e)l.push({type:2,index:o});else{let d=-1;for(;(d=s.data.indexOf(y,d+1))!==-1;)l.push({type:7,index:o}),d+=y.length-1}o++}}static createElement(e,t){let r=x.createElement("template");return r.innerHTML=e,r}};function S(i,e,t=i,r){if(e===A)return e;let s=r!==void 0?t._$Co?.[r]:t._$Cl,o=R(e)?void 0:e._$litDirective$;return s?.constructor!==o&&(s?._$AO?.(!1),o===void 0?s=void 0:(s=new o(i),s._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=s:t._$Cl=s),s!==void 0&&(e=S(i,s._$AS(i,e.values),s,r)),e}var B=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,s=(e?.creationScope??x).importNode(t,!0);b.currentNode=s;let o=b.nextNode(),n=0,h=0,l=r[0];for(;l!==void 0;){if(n===l.index){let p;l.type===2?p=new M(o,o.nextSibling,this,e):l.type===1?p=new l.ctor(o,l.name,l.strings,this,e):l.type===6&&(p=new J(o,this,e)),this._$AV.push(p),l=r[++h]}n!==l?.index&&(o=b.nextNode(),n++)}return b.currentNode=x,s}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},M=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,s){this.type=2,this._$AH=c,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=s,this._$Cv=s?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=S(this,e,t),R(e)?e===c||e==null||e===""?(this._$AH!==c&&this._$AR(),this._$AH=c):e!==this._$AH&&e!==A&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Le(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==c&&R(this._$AH)?this._$AA.nextSibling.data=e:this.T(x.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,s=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=T.createElement(ye(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===s)this._$AH.p(t);else{let o=new B(s,this),n=o.u(this.options);o.p(t),this.T(n),this._$AH=o}}_$AC(e){let t=me.get(e.strings);return t===void 0&&me.set(e.strings,t=new T(e)),t}k(e){Z(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,s=0;for(let o of e)s===t.length?t.push(r=new i(this.O(P()),this.O(P()),this,this.options)):r=t[s],r._$AI(o),s++;s<t.length&&(this._$AR(r&&r._$AB.nextSibling,s),t.length=s)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=ce(e).nextSibling;ce(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},w=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,s,o){this.type=1,this._$AH=c,this._$AN=void 0,this.element=e,this.name=t,this._$AM=s,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=c}_$AI(e,t=this,r,s){let o=this.strings,n=!1;if(o===void 0)e=S(this,e,t,0),n=!R(e)||e!==this._$AH&&e!==A,n&&(this._$AH=e);else{let h=e,l,p;for(e=o[0],l=0;l<o.length-1;l++)p=S(this,h[r+l],t,l),p===A&&(p=this._$AH[l]),n||=!R(p)||p!==this._$AH[l],p===c?e=c:e!==c&&(e+=(p??"")+o[l+1]),this._$AH[l]=p}n&&!s&&this.j(e)}j(e){e===c?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},V=class extends w{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===c?void 0:e}},W=class extends w{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==c)}},K=class extends w{constructor(e,t,r,s,o){super(e,t,r,s,o),this.type=5}_$AI(e,t=this){if((e=S(this,e,t,0)??c)===A)return;let r=this._$AH,s=e===c&&r!==c||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==c&&(r===c||s);s&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},J=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){S(this,e)}};var Ie=X.litHtmlPolyfillSupport;Ie?.(T,M),(X.litHtmlVersions??=[]).push("3.3.3");var _e=(i,e,t)=>{let r=t?.renderBefore??e,s=r._$litPart$;if(s===void 0){let o=t?.renderBefore??null;r._$litPart$=s=new M(e.insertBefore(P(),o),o,void 0,t??{})}return s._$AI(i),s};var Q=globalThis,f=class extends ${constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=_e(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return A}};f._$litElement$=!0,f.finalized=!0,Q.litElementHydrateSupport?.({LitElement:f});var Fe=Q.litElementPolyfillSupport;Fe?.({LitElement:f});(Q.litElementVersions??=[]).push("4.2.2");var De=document.querySelector('meta[name="airlock-token"]'),qe=De?.content??"",Y=class extends Error{status;constructor(e,t){super(t),this.status=e}};async function z(i){let e=await fetch(i,{headers:{"X-Airlock-Token":qe,Accept:"application/json"},credentials:"same-origin",cache:"no-store"});if(!e.ok){let t=`The server answered ${e.status}.`;try{let r=await e.json();typeof r.error=="string"&&r.error!==""&&(t=r.error)}catch{}throw new Y(e.status,t)}return await e.json()}var be=()=>z("api/v1/status"),I=["read","control","configure:entity","configure:helper"],xe=()=>z("api/v1/clients");function Ae(i,e,t){let r=new URLSearchParams({client:i});return e!==""&&r.set("area",e),t!==""&&r.set("domain",t),z(`api/v1/in-force?${r.toString()}`)}function Se(i,e){let t=new URLSearchParams({entity:i,client:e});return z(`api/v1/explain?${t.toString()}`)}var ee=class extends f{static properties={header:{}};constructor(){super(),this.header=""}static styles=m`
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",ee);var te=class extends f{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=m`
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
  `;connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await xe();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let r=this.clients[0];r!==void 0&&(this.client=r.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await Ae(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,r=this.client;this.explain=void 0;try{let s=await Se(e,r);if(t!==this.request)return;this.explain=s,this.error=""}catch(s){t===this.request&&this.fail(s)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?a`<div class="alert" role="alert">${this.error}</div>`:c:this.clients.length===0?a`<p>No MCP client is approved yet, so no rules apply to one.</p>`:a`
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
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:c}
      ${this.loading?a`<p>Loading…</p>`:c}
      ${this.inForce?this.renderInForce(this.inForce):c}
      ${this.explain?this.renderExplain(this.explain):c}
    `}renderInForce(e){let t=e.rows??[],r=this.explain?.row.entity_id;return a`
      <dl class="meta">
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>Profile</dt>
        <dd>${e.client.profile}</dd>
        <dt>List tools</dt>
        <dd>${this.renderCell(e.list_runs)}</dd>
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
          ${o?this.renderCell(o):a`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderCell(e){let t=e.effect==="allow"||e.effect==="ask"||e.effect==="deny",r=e.rules??[];return a`<span class="chip ${t?e.effect:""}">${e.effect}</span>${e.no_match?a`<span class="marker">no rule</span>`:c}${e.raised?a`<span class="marker">raised</span>`:c}
      ${e.stop?a`<span class="rules">stop: ${e.stop}</span>`:r.length>0?a`<span class="rules">${r.join(", ")}</span>`:c}`}renderExplain(e){let t=e.target,r=s=>(s??[]).length>0?(s??[]).join(", "):"—";return a`<section class="explain">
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
      ${I.map(s=>{let o=e.row.classes[s];if(o===void 0)return c;let n=e.matches[s]??[];return a`<h4>${s}: ${this.renderCell(o)}</h4>
          ${n.length===0?a`<p class="absent">No rule matches.</p>`:a`<ul>
                ${n.map(h=>a`<li><code>${h.rule}</code>: ${h.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",te);var we=m`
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
`,Ee=m`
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
`;var re=class extends f{static properties={status:{state:!0},error:{state:!0}};constructor(){super(),this.status=void 0,this.error=""}static styles=[we,m`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await be(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}render(){return a`<main>
      ${this.error?a`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card header="Rules in force"><airlock-in-force></airlock-in-force></airlock-card>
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
    </airlock-card>`}};customElements.define("airlock-app",re);var Ce=Ee.styleSheet;Ce&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Ce]);document.body.append(document.createElement("airlock-app"));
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
