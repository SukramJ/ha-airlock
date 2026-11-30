var I=globalThis,W=I.ShadowRoot&&(I.ShadyCSS===void 0||I.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,te=Symbol(),xe=new WeakMap,N=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==te)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(W&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=xe.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&xe.set(t,e))}return e}toString(){return this.cssText}},ke=i=>new N(typeof i=="string"?i:i+"",void 0,te),f=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,s,a)=>r+(n=>{if(n._$cssResult$===!0)return n.cssText;if(typeof n=="number")return n;throw Error("Value passed to 'css' function must be a 'css' function result: "+n+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(s)+i[a+1],i[0]);return new N(t,i,te)},Ae=(i,e)=>{if(W)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),s=I.litNonce;s!==void 0&&r.setAttribute("nonce",s),r.textContent=t.cssText,i.appendChild(r)}},re=W?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return ke(t)})(i):i;var{is:bt,defineProperty:$t,getOwnPropertyDescriptor:yt,getOwnPropertyNames:wt,getOwnPropertySymbols:_t,getPrototypeOf:xt}=Object,D=globalThis,Ce=D.trustedTypes,kt=Ce?Ce.emptyScript:"",At=D.reactiveElementPolyfillSupport,H=(i,e)=>i,ie={toAttribute(i,e){switch(e){case Boolean:i=i?kt:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},Se=(i,e)=>!bt(i,e),Ee={attribute:!0,type:String,converter:ie,reflect:!1,useDefault:!1,hasChanged:Se};Symbol.metadata??=Symbol("metadata"),D.litPropertyMetadata??=new WeakMap;var y=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Ee){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),s=this.getPropertyDescriptor(e,r,t);s!==void 0&&$t(this.prototype,e,s)}}static getPropertyDescriptor(e,t,r){let{get:s,set:a}=yt(this.prototype,e)??{get(){return this[t]},set(n){this[t]=n}};return{get:s,set(n){let h=s?.call(this);a?.call(this,n),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Ee}static _$Ei(){if(this.hasOwnProperty(H("elementProperties")))return;let e=xt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(H("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(H("properties"))){let t=this.properties,r=[...wt(t),..._t(t)];for(let s of r)this.createProperty(s,t[s])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,s]of t)this.elementProperties.set(r,s)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let s=this._$Eu(t,r);s!==void 0&&this._$Eh.set(s,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let s of r)t.unshift(re(s))}else e!==void 0&&t.push(re(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Ae(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),s=this.constructor._$Eu(e,r);if(s!==void 0&&r.reflect===!0){let a=(r.converter?.toAttribute!==void 0?r.converter:ie).toAttribute(t,r.type);this._$Em=e,a==null?this.removeAttribute(s):this.setAttribute(s,a),this._$Em=null}}_$AK(e,t){let r=this.constructor,s=r._$Eh.get(e);if(s!==void 0&&this._$Em!==s){let a=r.getPropertyOptions(s),n=typeof a.converter=="function"?{fromAttribute:a.converter}:a.converter?.fromAttribute!==void 0?a.converter:ie;this._$Em=s;let h=n.fromAttribute(t,a.type);this[s]=h??this._$Ej?.get(s)??h,this._$Em=null}}requestUpdate(e,t,r,s=!1,a){if(e!==void 0){let n=this.constructor;if(s===!1&&(a=this[e]),r??=n.getPropertyOptions(e),!((r.hasChanged??Se)(a,t)||r.useDefault&&r.reflect&&a===this._$Ej?.get(e)&&!this.hasAttribute(n._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:s,wrapped:a},n){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,n??t??this[e]),a!==!0||n!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),s===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[s,a]of this._$Ep)this[s]=a;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[s,a]of r){let{wrapped:n}=a,h=this[s];n!==!0||this._$AL.has(s)||h===void 0||this.C(s,void 0,a,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};y.elementStyles=[],y.shadowRootOptions={mode:"open"},y[H("elementProperties")]=new Map,y[H("finalized")]=new Map,At?.({ReactiveElement:y}),(D.reactiveElementVersions??=[]).push("2.1.2");var oe=globalThis,Te=i=>i,j=oe.trustedTypes,Pe=j?j.createPolicy("lit-html",{createHTML:i=>i}):void 0,ae="$lit$",w=`lit$${Math.random().toFixed(9).slice(2)}$`,ne="?"+w,Ct=`<${ne}>`,E=document,q=()=>E.createComment(""),U=i=>i===null||typeof i!="object"&&typeof i!="function",le=Array.isArray,ze=i=>le(i)||typeof i?.[Symbol.iterator]=="function",se=`[ 	
\f\r]`,z=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Re=/-->/g,Me=/>/g,A=RegExp(`>|${se}(?:([^\\s"'>=/]+)(${se}*=${se}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Le=/'/g,Ne=/"/g,qe=/^(?:script|style|textarea|title)$/i,de=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),o=de(1),Bt=de(2),Vt=de(3),_=Symbol.for("lit-noChange"),l=Symbol.for("lit-nothing"),He=new WeakMap,C=E.createTreeWalker(E,129);function Ue(i,e){if(!le(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return Pe!==void 0?Pe.createHTML(e):e}var Oe=(i,e)=>{let t=i.length-1,r=[],s,a=e===2?"<svg>":e===3?"<math>":"",n=z;for(let h=0;h<t;h++){let d=i[h],u,m,c=-1,g=0;for(;g<d.length&&(n.lastIndex=g,m=n.exec(d),m!==null);)g=n.lastIndex,n===z?m[1]==="!--"?n=Re:m[1]!==void 0?n=Me:m[2]!==void 0?(qe.test(m[2])&&(s=RegExp("</"+m[2],"g")),n=A):m[3]!==void 0&&(n=A):n===A?m[0]===">"?(n=s??z,c=-1):m[1]===void 0?c=-2:(c=n.lastIndex-m[2].length,u=m[1],n=m[3]===void 0?A:m[3]==='"'?Ne:Le):n===Ne||n===Le?n=A:n===Re||n===Me?n=z:(n=A,s=void 0);let p=n===A&&i[h+1].startsWith("/>")?" ":"";a+=n===z?d+Ct:c>=0?(r.push(u),d.slice(0,c)+ae+d.slice(c)+w+p):d+w+(c===-2?h:p)}return[Ue(i,a+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},O=class i{constructor({strings:e,_$litType$:t},r){let s;this.parts=[];let a=0,n=0,h=e.length-1,d=this.parts,[u,m]=Oe(e,t);if(this.el=i.createElement(u,r),C.currentNode=this.el.content,t===2||t===3){let c=this.el.content.firstChild;c.replaceWith(...c.childNodes)}for(;(s=C.nextNode())!==null&&d.length<h;){if(s.nodeType===1){if(s.hasAttributes())for(let c of s.getAttributeNames())if(c.endsWith(ae)){let g=m[n++],p=s.getAttribute(c).split(w),b=/([.?@])?(.*)/.exec(g);d.push({type:1,index:a,name:b[2],strings:p,ctor:b[1]==="."?B:b[1]==="?"?V:b[1]==="@"?J:T}),s.removeAttribute(c)}else c.startsWith(w)&&(d.push({type:6,index:a}),s.removeAttribute(c));if(qe.test(s.tagName)){let c=s.textContent.split(w),g=c.length-1;if(g>0){s.textContent=j?j.emptyScript:"";for(let p=0;p<g;p++)s.append(c[p],q()),C.nextNode(),d.push({type:2,index:++a});s.append(c[g],q())}}}else if(s.nodeType===8)if(s.data===ne)d.push({type:2,index:a});else{let c=-1;for(;(c=s.data.indexOf(w,c+1))!==-1;)d.push({type:7,index:a}),c+=w.length-1}a++}}static createElement(e,t){let r=E.createElement("template");return r.innerHTML=e,r}};function S(i,e,t=i,r){if(e===_)return e;let s=r!==void 0?t._$Co?.[r]:t._$Cl,a=U(e)?void 0:e._$litDirective$;return s?.constructor!==a&&(s?._$AO?.(!1),a===void 0?s=void 0:(s=new a(i),s._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=s:t._$Cl=s),s!==void 0&&(e=S(i,s._$AS(i,e.values),s,r)),e}var F=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,s=(e?.creationScope??E).importNode(t,!0);C.currentNode=s;let a=C.nextNode(),n=0,h=0,d=r[0];for(;d!==void 0;){if(n===d.index){let u;d.type===2?u=new P(a,a.nextSibling,this,e):d.type===1?u=new d.ctor(a,d.name,d.strings,this,e):d.type===6&&(u=new K(a,this,e)),this._$AV.push(u),d=r[++h]}n!==d?.index&&(a=C.nextNode(),n++)}return C.currentNode=E,s}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},P=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,s){this.type=2,this._$AH=l,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=s,this._$Cv=s?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=S(this,e,t),U(e)?e===l||e==null||e===""?(this._$AH!==l&&this._$AR(),this._$AH=l):e!==this._$AH&&e!==_&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):ze(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==l&&U(this._$AH)?this._$AA.nextSibling.data=e:this.T(E.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,s=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=O.createElement(Ue(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===s)this._$AH.p(t);else{let a=new F(s,this),n=a.u(this.options);a.p(t),this.T(n),this._$AH=a}}_$AC(e){let t=He.get(e.strings);return t===void 0&&He.set(e.strings,t=new O(e)),t}k(e){le(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,s=0;for(let a of e)s===t.length?t.push(r=new i(this.O(q()),this.O(q()),this,this.options)):r=t[s],r._$AI(a),s++;s<t.length&&(this._$AR(r&&r._$AB.nextSibling,s),t.length=s)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=Te(e).nextSibling;Te(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},T=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,s,a){this.type=1,this._$AH=l,this._$AN=void 0,this.element=e,this.name=t,this._$AM=s,this.options=a,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=l}_$AI(e,t=this,r,s){let a=this.strings,n=!1;if(a===void 0)e=S(this,e,t,0),n=!U(e)||e!==this._$AH&&e!==_,n&&(this._$AH=e);else{let h=e,d,u;for(e=a[0],d=0;d<a.length-1;d++)u=S(this,h[r+d],t,d),u===_&&(u=this._$AH[d]),n||=!U(u)||u!==this._$AH[d],u===l?e=l:e!==l&&(e+=(u??"")+a[d+1]),this._$AH[d]=u}n&&!s&&this.j(e)}j(e){e===l?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},B=class extends T{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===l?void 0:e}},V=class extends T{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==l)}},J=class extends T{constructor(e,t,r,s,a){super(e,t,r,s,a),this.type=5}_$AI(e,t=this){if((e=S(this,e,t,0)??l)===_)return;let r=this._$AH,s=e===l&&r!==l||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,a=e!==l&&(r===l||s);s&&this.element.removeEventListener(this.name,this,r),a&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},K=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){S(this,e)}},Ie={M:ae,P:w,A:ne,C:1,L:Oe,R:F,D:ze,V:S,I:P,H:T,N:V,U:J,B,F:K},Et=oe.litHtmlPolyfillSupport;Et?.(O,P),(oe.litHtmlVersions??=[]).push("3.3.3");var We=(i,e,t)=>{let r=t?.renderBefore??e,s=r._$litPart$;if(s===void 0){let a=t?.renderBefore??null;r._$litPart$=s=new P(e.insertBefore(q(),a),a,void 0,t??{})}return s._$AI(i),s};var ce=globalThis,v=class extends y{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=We(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return _}};v._$litElement$=!0,v.finalized=!0,ce.litElementHydrateSupport?.({LitElement:v});var St=ce.litElementPolyfillSupport;St?.({LitElement:v});(ce.litElementVersions??=[]).push("4.2.2");var Tt=document.querySelector('meta[name="airlock-token"]'),De=Tt?.content??"",he=class extends Error{status;constructor(e,t){super(t),this.status=e}};function x(i){return je(i,{headers:{"X-Airlock-Token":De,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function R(i,e){return je(i,{method:"POST",headers:{"X-Airlock-Token":De,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function je(i,e){let t=await fetch(i,e);if(!t.ok){let r=`The server answered ${t.status}.`;try{let s=await t.json();typeof s.error=="string"&&s.error!==""&&(r=s.error)}catch{}throw new he(t.status,r)}return await t.json()}var Fe=()=>x("api/v1/status"),Z=["read","control","configure:entity","configure:helper"],pe=()=>x("api/v1/clients");async function G(){let i=await pe(),e=[];for(let t of i.clients??[])e.some(r=>r.id===t.id&&r.profile===t.profile)||e.push(t);return e.sort((t,r)=>t.id===r.id?t.profile.localeCompare(r.profile):t.id<r.id?-1:1),{clients:e}}var Be=()=>x("api/v1/clients/waiting");function Ve(i,e,t){return R("api/v1/clients/decide",{code:i,approve:e,profile:t})}function Je(i){return R("api/v1/halt",{engage:i})}function Ke(i){return R("api/v1/clients/revoke",{grant:i})}function Ze(i,e,t){let r=new URLSearchParams({client:i});return e!==""&&r.set("area",e),t!==""&&r.set("domain",t),x(`api/v1/in-force?${r.toString()}`)}function Ge(i,e){let t=new URLSearchParams({entity:i,client:e});return x(`api/v1/explain?${t.toString()}`)}var Xe=()=>x("api/v1/tools");function Qe(i,e,t){return R("api/v1/what-if",{client:i,tool:e,arguments:t})}function Ye(i){return x(i>0?`api/v1/audit?before=${i}`:"api/v1/audit")}var et=()=>x("api/v1/changes");function tt(i){return R("api/v1/changes/undo",{id:i})}var rt=()=>x("api/v1/approvals");function it(i,e){return R("api/v1/approvals/decide",{id:i,approve:e})}var Pt=1e4;function Rt(i){return i<60?`${i} s`:`${Math.floor(i/60)} min ${i%60} s`}function Mt(i){return i.change?i.change.creation?"Creates":i.change.deletion?"Deletes":"Changes":""}var ue=class extends v{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=f`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Pt)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await rt();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await it(e,t),this.message=t?"Approved. The call runs when the application repeats it.":"Denied. The call does not run.",this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",await this.load()}}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderList(this.waiting):l}
    `}renderList(e){return e.length===0?o`<p>No call is waiting.</p>`:e.map(t=>this.renderCall(t))}renderCall(e){let t=e.change;return o`<section>
      <p><strong>${e.summary}</strong></p>
      <dl>
        ${e.entities.map(r=>o`<dt>Entity</dt>
              <dd>${r.id}${r.name?` — ${r.name}`:""}</dd>
              <dt>State now</dt>
              <dd>${r.known?r.state:"not known"}</dd>`)}
        ${t?o`<dt>${Mt(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:l}
        <dt>Requested by</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>Tool</dt>
        <dd>${e.tool}</dd>
        <dt>Arguments</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>Waiting since</dt>
        <dd>${Rt(e.waiting_seconds)}</dd>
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
            </p>`:l}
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
      <td>${e.in_before?o`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?o`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-approvals",ue);var st=400;function Lt(i){if(i==null)return"";let e=JSON.stringify(i),t=Array.from(e);return t.length>st?`${t.slice(0,st).join("")} …`:e}function Nt(i){return i.replace("T"," ").replace(/(\.\d+)?Z$/,"")}var ge=class extends v{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=f`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let r=await Ye(e);if(t!==this.request)return;this.page=r,this.from=e,this.error=""}catch(r){t===this.request&&(this.error=r instanceof Error?r.message:String(r))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${e?this.renderPage(e):l}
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
    `}renderRecord(e){let t=Lt(e.arguments),r=e.rules??[];return o`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap">${Nt(e.time)}</td>
      <td>${e.event}</td>
      <td>${e.client??""}${e.approver?o`<br /><small>by ${e.approver}</small>`:l}</td>
      <td>${e.tool??""}${t?o`<br /><code>${t}</code>`:l}</td>
      <td>
        ${e.decision??""}${e.omitted?` · ${e.omitted} omitted`:""}
        ${r.length>0?o`<br /><small>${r.join(", ")}</small>`:l}
      </td>
      <td>
        ${e.result??""}${e.duration_ms?o`<br /><small>${e.duration_ms} ms</small>`:l}
      </td>
    </tr>`}};customElements.define("airlock-audit",ge);var fe=class extends v{static properties={header:{}};constructor(){super(),this.header=""}static styles=f`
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",fe);function ot(i){return i.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")}function Ht(i){return i.change.creation?"Created":i.change.deletion?"Deleted":"Changed"}var ve=class extends v{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=f`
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await et();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await tt(e),this.message="Undone. The object is as it was before the change.",this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.made?this.renderList(this.made):l}
    `}renderList(e){return e.length===0?o`<p>No configuration was changed through ha-airlock.</p>`:o`
      <p class="note">
        Times are UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo
        writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.
      </p>
      ${e.map(t=>this.renderChange(t))}
    `}renderChange(e){let t=e.change;return o`<section>
      <p>
        <strong>${Ht(e)} ${t.kind}${t.object?` ${t.object}`:""}</strong>
        ${e.failed?o`<span class="warn">— not made: ${e.failed}</span>`:e.undone?o`— undone ${ot(e.undone.time)} <small>by ${e.undone.by}</small>`:l}
        <br /><small
          >${ot(e.time)} · ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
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
          </button>`:l}
    </section>`}renderRow(e){return o`<tr class=${e.changed?"changed":""}>
      <td>${e.field}</td>
      <td>${e.in_before?o`<code>${e.before}</code>`:l}</td>
      <td>${e.in_after?o`<code>${e.after}</code>`:l}</td>
    </tr>`}};customElements.define("airlock-changes",ve);var at={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},nt=i=>(...e)=>({_$litDirective$:i,values:e}),X=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:zt}=Ie,lt=i=>i;var dt=()=>document.createComment(""),M=(i,e,t)=>{let r=i._$AA.parentNode,s=e===void 0?i._$AB:e._$AA;if(t===void 0){let a=r.insertBefore(dt(),s),n=r.insertBefore(dt(),s);t=new zt(a,n,i,i.options)}else{let a=t._$AB.nextSibling,n=t._$AM,h=n!==i;if(h){let d;t._$AQ?.(i),t._$AM=i,t._$AP!==void 0&&(d=i._$AU)!==n._$AU&&t._$AP(d)}if(a!==s||h){let d=t._$AA;for(;d!==a;){let u=lt(d).nextSibling;lt(r).insertBefore(d,s),d=u}}}return t},k=(i,e,t=i)=>(i._$AI(e,t),i),qt={},ct=(i,e=qt)=>i._$AH=e,ht=i=>i._$AH,Q=i=>{i._$AR(),i._$AA.remove()};var pt=(i,e,t)=>{let r=new Map;for(let s=e;s<=t;s++)r.set(i[s],s);return r},me=nt(class extends X{constructor(i){if(super(i),i.type!==at.CHILD)throw Error("repeat() can only be used in text expressions")}dt(i,e,t){let r;t===void 0?t=e:e!==void 0&&(r=e);let s=[],a=[],n=0;for(let h of i)s[n]=r?r(h,n):n,a[n]=t(h,n),n++;return{values:a,keys:s}}render(i,e,t){return this.dt(i,e,t).values}update(i,[e,t,r]){let s=ht(i),{values:a,keys:n}=this.dt(e,t,r);if(!Array.isArray(s))return this.ut=n,a;let h=this.ut??=[],d=[],u,m,c=0,g=s.length-1,p=0,b=a.length-1;for(;c<=g&&p<=b;)if(s[c]===null)c++;else if(s[g]===null)g--;else if(h[c]===n[p])d[p]=k(s[c],a[p]),c++,p++;else if(h[g]===n[b])d[b]=k(s[g],a[b]),g--,b--;else if(h[c]===n[b])d[b]=k(s[c],a[b]),M(i,d[b+1],s[c]),c++,b--;else if(h[g]===n[p])d[p]=k(s[g],a[p]),M(i,s[c],s[g]),g--,p++;else if(u===void 0&&(u=pt(n,p,b),m=pt(h,c,g)),u.has(h[c]))if(u.has(h[g])){let $=m.get(n[p]),ee=$!==void 0?s[$]:null;if(ee===null){let _e=M(i,s[c]);k(_e,a[p]),d[p]=_e}else d[p]=k(ee,a[p]),M(i,s[c],ee),s[$]=null;p++}else Q(s[g]),g--;else Q(s[c]),c++;for(;p<=b;){let $=M(i,d[b+1]);k($,a[p]),d[p++]=$}for(;c<=g;){let $=s[c++];$!==null&&Q($)}return this.ut=n,ct(i,d),_}});var Ut=1e4;function ut(i){return i.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")+" UTC"}function Ot(i){return i<60?`${i} s`:`${Math.floor(i/60)} min ${i%60} s`}var be=class extends v{static properties={waiting:{state:!0},approved:{state:!0},profiles:{state:!0},chosen:{state:!0},confirm:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.approved=void 0,this.profiles=[],this.chosen={},this.confirm="",this.error="",this.failure="",this.message="",this.busy=""}static styles=f`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},Ut)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([Be(),pe()]);if(e!==this.request)return;this.waiting=t.waiting,this.profiles=t.profiles,this.approved=r.clients??[],this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async press(e,t){if(this.busy===""){this.busy=e;try{this.message=await t(),this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",this.confirm="",await this.load()}}}decide(e,t){let r=t?this.chosen[e]??"":"";this.press(e,async()=>(await Ve(e,t,r),t?`Approved with the profile ${r}. The application continues on its own.`:"Denied. The application is told so."))}revoke(e){this.press(e,async()=>(await Ke(e),"Access revoked. The application's tokens no longer work."))}onProfile(e,t){this.chosen={...this.chosen,[e]:t.target.value}}render(){return o`
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:l}
      ${this.message?o`<div class="done" role="status">${this.message}</div>`:l}
      ${this.waiting?this.renderWaiting(this.waiting):l}
      ${this.approved?this.renderApproved(this.approved):l}
    `}renderWaiting(e){return o`<h3>Waiting for your approval</h3>
      ${e.length===0?o`<p>No application is waiting.</p>`:me(e,t=>t.code,t=>this.renderRequest(t))}`}renderRequest(e){let t=this.chosen[e.code]??"";return o`<section>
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
              >`:l}
        </dd>
        <dt>Waiting since</dt>
        <dd>${Ot(e.waiting_seconds)}</dd>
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
      ${e.length===0?o`<p>No application is approved.</p>`:me(e,t=>t.grant,t=>this.renderGrant(t))}`}renderGrant(e){return o`<section>
      <dl>
        <dt>Application</dt>
        <dd>${e.name?`${e.name} (${e.id})`:e.id}</dd>
        <dt>Profile</dt>
        <dd>${e.profile}</dd>
        <dt>Approved</dt>
        <dd>${ut(e.created)}</dd>
        <dt>Last used</dt>
        <dd>${ut(e.last_used)}</dd>
      </dl>
      ${this.confirm===e.grant?o`<p>Revoke this access? The application's tokens stop working at once.</p>
            <button ?disabled=${this.busy!==""} @click=${()=>this.revoke(e.grant)}>
              ${this.busy===e.grant?"Sending …":"Revoke"}
            </button>
            <button ?disabled=${this.busy!==""} @click=${()=>this.confirm=""}>Cancel</button>`:o`<button ?disabled=${this.busy!==""} @click=${()=>this.confirm=e.grant}>Revoke access</button>`}
    </section>`}};customElements.define("airlock-clients",be);var Y=f`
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
`;function L(i){let e=i.effect==="allow"||i.effect==="ask"||i.effect==="deny",t=i.rules??[];return o`${i.effect?o`<span class="chip ${e?i.effect:""}">${i.effect}</span>`:l}${i.no_match?o`<span class="marker">no rule</span>`:l}${i.raised?o`<span class="marker">raised</span>`:l}
    ${i.stop?o`<span class="rules">stop: ${i.stop}</span>`:t.length>0?o`<span class="rules">${t.join(", ")}</span>`:l}`}var $e=class extends v{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[Y,f`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await G();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let r=this.clients[0];r!==void 0&&(this.client=r.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await Ze(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,r=this.client;this.explain=void 0;try{let s=await Ge(e,r);if(t!==this.request)return;this.explain=s,this.error=""}catch(s){t===this.request&&this.fail(s)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?o`<p>No MCP client is approved yet, so no rules apply to one.</p>`:o`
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
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?o`<p>Loading…</p>`:l}
      ${this.inForce?this.renderInForce(this.inForce):l}
      ${this.explain?this.renderExplain(this.explain):l}
    `}renderInForce(e){let t=e.rows??[],r=this.explain?.row.entity_id;return o`
      <dl class="meta">
        <dt>Rules</dt>
        <dd><code>${e.rules_hash}</code></dd>
        <dt>Profile</dt>
        <dd>${e.client.profile}</dd>
        <dt>List tools</dt>
        <dd>${L(e.list_runs)}</dd>
      </dl>
      ${t.length===0?o`<p>No entity matches.</p>`:o`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>Entity</th>
                  <th>Area</th>
                  ${Z.map(s=>o`<th>${s}</th>`)}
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
      ${Z.map(s=>{let a=e.classes[s];return o`<td>
          ${a?L(a):o`<span class="absent">—</span>`}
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
      ${Z.map(s=>{let a=e.row.classes[s];if(a===void 0)return l;let n=e.matches[s]??[];return o`<h4>${s}: ${L(a)}</h4>
          ${n.length===0?o`<p class="absent">No rule matches.</p>`:o`<ul>
                ${n.map(h=>o`<li><code>${h.rule}</code>: ${h.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",$e);var gt={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function It(i){let e={};if(typeof i=="object"&&i!==null){let t=i,r=Array.isArray(t.required)?t.required.filter(s=>typeof s=="string"):[];for(let s of r){let a=t.properties?.[s]?.type;e[s]=typeof a=="string"&&a in gt?gt[a]:null}}return JSON.stringify(e,null,2)}var ye=class extends v{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[Y,f`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([G(),Xe()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=r.tools??[],this.client=this.clients[0]?.id??"";let s=this.tools[0];s!==void 0&&this.selectTool(s),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=It(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,r=this.tools?.find(s=>s.name===t);r!==void 0&&this.selectTool(r)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let r;try{r=JSON.parse(this.args)}catch{this.error="The arguments are not JSON.";return}this.loading=!0;try{let s=await Qe(this.client,this.tool,r);if(t!==this.request)return;this.answer=s,this.error=""}catch(s){t===this.request&&this.fail(s)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:l:this.clients.length===0?o`<p>No MCP client is approved yet, so no call can be foreseen.</p>`:o`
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
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:l}
      ${this.loading?o`<p>Asking…</p>`:l} ${this.answer?this.renderAnswer(this.answer):l}
    `}renderAnswer(e){let t;return e.refusal?t="Refused before it runs.":e.filtered?t="Runs; the filter then decides each item, so the rules above say only that the list runs.":e.needs_approval?t="Waits for the owner's approval in this page.":t="Runs.",o`<dl>
      ${e.halted?o`<dt>Kill switch</dt>
            <dd class="halted">Engaged: the call is refused for that alone. Below is what it meets once released.</dd>`:l}
      <dt>Decision</dt>
      <dd>${L(e)}</dd>
      <dt>Outcome</dt>
      <dd>${t}</dd>
      ${e.refusal?o`<dt>Record</dt>
            <dd><code>${e.refusal}</code></dd>`:l}
      ${e.object?o`<dt>Changes</dt>
            <dd><code>${e.object}</code></dd>`:l}
      <dt>Tool</dt>
      <dd>${e.tool.name} (${e.tool.tier||"—"}, ${e.tool.class||"—"})</dd>
      <dt>Profile</dt>
      <dd>${e.client.profile}</dd>
      <dt>Rules</dt>
      <dd><code>${e.rules_hash}</code></dd>
    </dl>`}};customElements.define("airlock-what-if",ye);var ft=f`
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
`,vt=f`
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
`;var we=class extends v{static properties={status:{state:!0},error:{state:!0},failure:{state:!0},confirm:{state:!0},busy:{state:!0}};constructor(){super(),this.status=void 0,this.error="",this.failure="",this.confirm=!1,this.busy=!1}static styles=[ft,f`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await Fe(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}async setHalt(e){if(!this.busy){if(!e&&!this.confirm){this.confirm=!0;return}this.busy=!0,this.confirm=!1;try{await Je(e),this.failure=""}catch(t){this.failure=t instanceof Error?t.message:String(t)}finally{this.busy=!1,await this.load()}}}render(){return o`<main>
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
          <div>${this.renderSwitch(e.halted)}</div>
          ${this.failure?o`<div class="alert" role="alert">${this.failure}</div>`:null}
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
    </airlock-card>`}renderSwitch(e){return e?o`<button ?disabled=${this.busy} @click=${()=>this.setHalt(!1)}>
        ${this.confirm?"Press again to release: tools run again":"Release"}
      </button>
      ${this.confirm?o`<button @click=${()=>this.confirm=!1}>Cancel</button>`:null}`:o`<button class="stop" ?disabled=${this.busy} @click=${()=>this.setHalt(!0)}>
        Halt all tool calls
      </button>`}};customElements.define("airlock-app",we);var mt=vt.styleSheet;mt&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,mt]);document.body.append(document.createElement("airlock-app"));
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
