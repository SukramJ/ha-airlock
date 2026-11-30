var q=globalThis,U=q.ShadowRoot&&(q.ShadyCSS===void 0||q.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,F=Symbol(),he=new WeakMap,S=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==F)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(U&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=he.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&he.set(t,e))}return e}toString(){return this.cssText}},pe=s=>new S(typeof s=="string"?s:s+"",void 0,F),p=(s,...e)=>{let t=s.length===1?s[0]:e.reduce((r,i,a)=>r+(l=>{if(l._$cssResult$===!0)return l.cssText;if(typeof l=="number")return l;throw Error("Value passed to 'css' function must be a 'css' function result: "+l+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+s[a+1],s[0]);return new S(t,s,F)},ue=(s,e)=>{if(U)s.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),i=q.litNonce;i!==void 0&&r.setAttribute("nonce",i),r.textContent=t.cssText,s.appendChild(r)}},W=U?s=>s:s=>s instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return pe(t)})(s):s;var{is:Je,defineProperty:Ke,getOwnPropertyDescriptor:Ze,getOwnPropertyNames:Xe,getOwnPropertySymbols:Ge,getPrototypeOf:Qe}=Object,H=globalThis,ge=H.trustedTypes,Ye=ge?ge.emptyScript:"",et=H.reactiveElementPolyfillSupport,T=(s,e)=>s,B={toAttribute(s,e){switch(e){case Boolean:s=s?Ye:null;break;case Object:case Array:s=s==null?s:JSON.stringify(s)}return s},fromAttribute(s,e){let t=s;switch(e){case Boolean:t=s!==null;break;case Number:t=s===null?null:Number(s);break;case Object:case Array:try{t=JSON.parse(s)}catch{t=null}}return t}},me=(s,e)=>!Je(s,e),fe={attribute:!0,type:String,converter:B,reflect:!1,useDefault:!1,hasChanged:me};Symbol.metadata??=Symbol("metadata"),H.litPropertyMetadata??=new WeakMap;var v=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=fe){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),i=this.getPropertyDescriptor(e,r,t);i!==void 0&&Ke(this.prototype,e,i)}}static getPropertyDescriptor(e,t,r){let{get:i,set:a}=Ze(this.prototype,e)??{get(){return this[t]},set(l){this[t]=l}};return{get:i,set(l){let h=i?.call(this);a?.call(this,l),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??fe}static _$Ei(){if(this.hasOwnProperty(T("elementProperties")))return;let e=Qe(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(T("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(T("properties"))){let t=this.properties,r=[...Xe(t),...Ge(t)];for(let i of r)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,i]of t)this.elementProperties.set(r,i)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let i=this._$Eu(t,r);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let i of r)t.unshift(W(i))}else e!==void 0&&t.push(W(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return ue(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,r);if(i!==void 0&&r.reflect===!0){let a=(r.converter?.toAttribute!==void 0?r.converter:B).toAttribute(t,r.type);this._$Em=e,a==null?this.removeAttribute(i):this.setAttribute(i,a),this._$Em=null}}_$AK(e,t){let r=this.constructor,i=r._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let a=r.getPropertyOptions(i),l=typeof a.converter=="function"?{fromAttribute:a.converter}:a.converter?.fromAttribute!==void 0?a.converter:B;this._$Em=i;let h=l.fromAttribute(t,a.type);this[i]=h??this._$Ej?.get(i)??h,this._$Em=null}}requestUpdate(e,t,r,i=!1,a){if(e!==void 0){let l=this.constructor;if(i===!1&&(a=this[e]),r??=l.getPropertyOptions(e),!((r.hasChanged??me)(a,t)||r.useDefault&&r.reflect&&a===this._$Ej?.get(e)&&!this.hasAttribute(l._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:i,wrapped:a},l){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,l??t??this[e]),a!==!0||l!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,a]of this._$Ep)this[i]=a;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[i,a]of r){let{wrapped:l}=a,h=this[i];l!==!0||this._$AL.has(i)||h===void 0||this.C(i,void 0,a,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};v.elementStyles=[],v.shadowRootOptions={mode:"open"},v[T("elementProperties")]=new Map,v[T("finalized")]=new Map,et?.({ReactiveElement:v}),(H.reactiveElementVersions??=[]).push("2.1.2");var Q=globalThis,ve=s=>s,O=Q.trustedTypes,be=O?O.createPolicy("lit-html",{createHTML:s=>s}):void 0,ke="$lit$",$=`lit$${Math.random().toFixed(9).slice(2)}$`,Ae="?"+$,tt=`<${Ae}>`,_=document,R=()=>_.createComment(""),M=s=>s===null||typeof s!="object"&&typeof s!="function",Y=Array.isArray,rt=s=>Y(s)||typeof s?.[Symbol.iterator]=="function",V=`[ 	
\f\r]`,P=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,$e=/-->/g,ye=/>/g,w=RegExp(`>|${V}(?:([^\\s"'>=/]+)(${V}*=${V}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),we=/'/g,xe=/"/g,Ce=/^(?:script|style|textarea|title)$/i,ee=s=>(e,...t)=>({_$litType$:s,strings:e,values:t}),o=ee(1),bt=ee(2),$t=ee(3),k=Symbol.for("lit-noChange"),n=Symbol.for("lit-nothing"),_e=new WeakMap,x=_.createTreeWalker(_,129);function Ee(s,e){if(!Y(s)||!s.hasOwnProperty("raw"))throw Error("invalid template strings array");return be!==void 0?be.createHTML(e):e}var st=(s,e)=>{let t=s.length-1,r=[],i,a=e===2?"<svg>":e===3?"<math>":"",l=P;for(let h=0;h<t;h++){let d=s[h],g,f,c=-1,m=0;for(;m<d.length&&(l.lastIndex=m,f=l.exec(d),f!==null);)m=l.lastIndex,l===P?f[1]==="!--"?l=$e:f[1]!==void 0?l=ye:f[2]!==void 0?(Ce.test(f[2])&&(i=RegExp("</"+f[2],"g")),l=w):f[3]!==void 0&&(l=w):l===w?f[0]===">"?(l=i??P,c=-1):f[1]===void 0?c=-2:(c=l.lastIndex-f[2].length,g=f[1],l=f[3]===void 0?w:f[3]==='"'?xe:we):l===xe||l===we?l=w:l===$e||l===ye?l=P:(l=w,i=void 0);let b=l===w&&s[h+1].startsWith("/>")?" ":"";a+=l===P?d+tt:c>=0?(r.push(g),d.slice(0,c)+ke+d.slice(c)+$+b):d+$+(c===-2?h:b)}return[Ee(s,a+(s[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},N=class s{constructor({strings:e,_$litType$:t},r){let i;this.parts=[];let a=0,l=0,h=e.length-1,d=this.parts,[g,f]=st(e,t);if(this.el=s.createElement(g,r),x.currentNode=this.el.content,t===2||t===3){let c=this.el.content.firstChild;c.replaceWith(...c.childNodes)}for(;(i=x.nextNode())!==null&&d.length<h;){if(i.nodeType===1){if(i.hasAttributes())for(let c of i.getAttributeNames())if(c.endsWith(ke)){let m=f[l++],b=i.getAttribute(c).split($),L=/([.?@])?(.*)/.exec(m);d.push({type:1,index:a,name:L[2],strings:b,ctor:L[1]==="."?K:L[1]==="?"?Z:L[1]==="@"?X:C}),i.removeAttribute(c)}else c.startsWith($)&&(d.push({type:6,index:a}),i.removeAttribute(c));if(Ce.test(i.tagName)){let c=i.textContent.split($),m=c.length-1;if(m>0){i.textContent=O?O.emptyScript:"";for(let b=0;b<m;b++)i.append(c[b],R()),x.nextNode(),d.push({type:2,index:++a});i.append(c[m],R())}}}else if(i.nodeType===8)if(i.data===Ae)d.push({type:2,index:a});else{let c=-1;for(;(c=i.data.indexOf($,c+1))!==-1;)d.push({type:7,index:a}),c+=$.length-1}a++}}static createElement(e,t){let r=_.createElement("template");return r.innerHTML=e,r}};function A(s,e,t=s,r){if(e===k)return e;let i=r!==void 0?t._$Co?.[r]:t._$Cl,a=M(e)?void 0:e._$litDirective$;return i?.constructor!==a&&(i?._$AO?.(!1),a===void 0?i=void 0:(i=new a(s),i._$AT(s,t,r)),r!==void 0?(t._$Co??=[])[r]=i:t._$Cl=i),i!==void 0&&(e=A(s,i._$AS(s,e.values),i,r)),e}var J=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,i=(e?.creationScope??_).importNode(t,!0);x.currentNode=i;let a=x.nextNode(),l=0,h=0,d=r[0];for(;d!==void 0;){if(l===d.index){let g;d.type===2?g=new z(a,a.nextSibling,this,e):d.type===1?g=new d.ctor(a,d.name,d.strings,this,e):d.type===6&&(g=new G(a,this,e)),this._$AV.push(g),d=r[++h]}l!==d?.index&&(a=x.nextNode(),l++)}return x.currentNode=_,i}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},z=class s{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,i){this.type=2,this._$AH=n,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=A(this,e,t),M(e)?e===n||e==null||e===""?(this._$AH!==n&&this._$AR(),this._$AH=n):e!==this._$AH&&e!==k&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):rt(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==n&&M(this._$AH)?this._$AA.nextSibling.data=e:this.T(_.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,i=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=N.createElement(Ee(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===i)this._$AH.p(t);else{let a=new J(i,this),l=a.u(this.options);a.p(t),this.T(l),this._$AH=a}}_$AC(e){let t=_e.get(e.strings);return t===void 0&&_e.set(e.strings,t=new N(e)),t}k(e){Y(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,i=0;for(let a of e)i===t.length?t.push(r=new s(this.O(R()),this.O(R()),this,this.options)):r=t[i],r._$AI(a),i++;i<t.length&&(this._$AR(r&&r._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=ve(e).nextSibling;ve(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},C=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,i,a){this.type=1,this._$AH=n,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=a,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=n}_$AI(e,t=this,r,i){let a=this.strings,l=!1;if(a===void 0)e=A(this,e,t,0),l=!M(e)||e!==this._$AH&&e!==k,l&&(this._$AH=e);else{let h=e,d,g;for(e=a[0],d=0;d<a.length-1;d++)g=A(this,h[r+d],t,d),g===k&&(g=this._$AH[d]),l||=!M(g)||g!==this._$AH[d],g===n?e=n:e!==n&&(e+=(g??"")+a[d+1]),this._$AH[d]=g}l&&!i&&this.j(e)}j(e){e===n?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},K=class extends C{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===n?void 0:e}},Z=class extends C{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==n)}},X=class extends C{constructor(e,t,r,i,a){super(e,t,r,i,a),this.type=5}_$AI(e,t=this){if((e=A(this,e,t,0)??n)===k)return;let r=this._$AH,i=e===n&&r!==n||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,a=e!==n&&(r===n||i);i&&this.element.removeEventListener(this.name,this,r),a&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},G=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){A(this,e)}};var it=Q.litHtmlPolyfillSupport;it?.(N,z),(Q.litHtmlVersions??=[]).push("3.3.3");var Se=(s,e,t)=>{let r=t?.renderBefore??e,i=r._$litPart$;if(i===void 0){let a=t?.renderBefore??null;r._$litPart$=i=new z(e.insertBefore(R(),a),a,void 0,t??{})}return i._$AI(s),i};var te=globalThis,u=class extends v{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Se(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return k}};u._$litElement$=!0,u.finalized=!0,te.litElementHydrateSupport?.({LitElement:u});var ot=te.litElementPolyfillSupport;ot?.({LitElement:u});(te.litElementVersions??=[]).push("4.2.2");var at=document.querySelector('meta[name="airlock-token"]'),Te=at?.content??"",re=class extends Error{status;constructor(e,t){super(t),this.status=e}};function y(s){return Pe(s,{headers:{"X-Airlock-Token":Te,Accept:"application/json"},credentials:"same-origin",cache:"no-store"})}function se(s,e){return Pe(s,{method:"POST",headers:{"X-Airlock-Token":Te,Accept:"application/json","Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify(e)})}async function Pe(s,e){let t=await fetch(s,e);if(!t.ok){let r=`The server answered ${t.status}.`;try{let i=await t.json();typeof i.error=="string"&&i.error!==""&&(r=i.error)}catch{}throw new re(t.status,r)}return await t.json()}var Re=()=>y("api/v1/status"),j=["read","control","configure:entity","configure:helper"],I=()=>y("api/v1/clients");function Me(s,e,t){let r=new URLSearchParams({client:s});return e!==""&&r.set("area",e),t!==""&&r.set("domain",t),y(`api/v1/in-force?${r.toString()}`)}function Ne(s,e){let t=new URLSearchParams({entity:s,client:e});return y(`api/v1/explain?${t.toString()}`)}var ze=()=>y("api/v1/tools");function Le(s,e,t){return se("api/v1/what-if",{client:s,tool:e,arguments:t})}function qe(s){return y(s>0?`api/v1/audit?before=${s}`:"api/v1/audit")}var Ue=()=>y("api/v1/changes");function He(s){return se("api/v1/changes/undo",{id:s})}var Oe=()=>y("api/v1/approvals");function je(s,e){return se("api/v1/approvals/decide",{id:s,approve:e})}var nt=1e4;function lt(s){return s<60?`${s} s`:`${Math.floor(s/60)} min ${s%60} s`}function dt(s){return s.change?s.change.creation?"Creates":s.change.deletion?"Deletes":"Changes":""}var ie=class extends u{static properties={waiting:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;timer;constructor(){super(),this.waiting=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(),this.timer=window.setInterval(()=>{this.busy===""&&this.load()},nt)}disconnectedCallback(){super.disconnectedCallback(),window.clearInterval(this.timer),this.timer=void 0}async load(){let e=++this.request;try{let t=await Oe();if(e!==this.request)return;this.waiting=t.approvals,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async decide(e,t){if(this.busy===""){this.busy=e;try{await je(e,t),this.message=t?"Approved. The call runs when the application repeats it.":"Denied. The call does not run.",this.failure=""}catch(r){this.message="",this.failure=r instanceof Error?r.message:String(r)}finally{this.busy="",await this.load()}}}render(){return o`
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
        ${t?o`<dt>${dt(e)}</dt>
              <dd>${t.kind}${t.object?` ${t.object}`:""}${t.name?` — ${t.name}`:""}</dd>`:n}
        <dt>Requested by</dt>
        <dd>${e.client_name?`${e.client_name} (${e.client})`:e.client}</dd>
        <dt>Tool</dt>
        <dd>${e.tool}</dd>
        <dt>Arguments</dt>
        <dd><code>${e.arguments}</code></dd>
        <dt>Waiting since</dt>
        <dd>${lt(e.waiting_seconds)}</dd>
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
    </tr>`}};customElements.define("airlock-approvals",ie);var Ie=400;function ct(s){if(s==null)return"";let e=JSON.stringify(s),t=Array.from(e);return t.length>Ie?`${t.slice(0,Ie).join("")} …`:e}function ht(s){return s.replace("T"," ").replace(/(\.\d+)?Z$/,"")}var oe=class extends u{static properties={page:{state:!0},from:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.page=void 0,this.from=0,this.error="",this.loading=!1}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load(0)}async load(e){let t=++this.request;this.loading=!0;try{let r=await qe(e);if(t!==this.request)return;this.page=r,this.from=e,this.error=""}catch(r){t===this.request&&(this.error=r instanceof Error?r.message:String(r))}finally{t===this.request&&(this.loading=!1)}}render(){let e=this.page;return o`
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
    `}renderRecord(e){let t=ct(e.arguments),r=e.rules??[];return o`<tr>
      <td class="nowrap">${e.seq}</td>
      <td class="nowrap">${ht(e.time)}</td>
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
    </tr>`}};customElements.define("airlock-audit",oe);var ae=class extends u{static properties={header:{}};constructor(){super(),this.header=""}static styles=p`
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
      <div class="content"><slot></slot></div>`}};customElements.define("airlock-card",ae);function De(s){return s.replace("T"," ").replace(/:\d\d(\.\d+)?Z$/,"")}function pt(s){return s.change.creation?"Created":s.change.deletion?"Deleted":"Changed"}var ne=class extends u{static properties={made:{state:!0},error:{state:!0},failure:{state:!0},message:{state:!0},busy:{state:!0}};request=0;constructor(){super(),this.made=void 0,this.error="",this.failure="",this.message="",this.busy=""}static styles=p`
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
  `;connectedCallback(){super.connectedCallback(),this.load()}async load(){let e=++this.request;try{let t=await Ue();if(e!==this.request)return;this.made=t.changes,this.error=""}catch(t){e===this.request&&(this.error=t instanceof Error?t.message:String(t))}}async undo(e){if(this.busy===""){this.busy=e;try{await He(e),this.message="Undone. The object is as it was before the change.",this.failure=""}catch(t){this.message="",this.failure=t instanceof Error?t.message:String(t)}finally{this.busy="",await this.load()}}}render(){return o`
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
        <strong>${pt(e)} ${t.kind}${t.object?` ${t.object}`:""}</strong>
        ${e.failed?o`<span class="warn">— not made: ${e.failed}</span>`:e.undone?o`— undone ${De(e.undone.time)} <small>by ${e.undone.by}</small>`:n}
        <br /><small
          >${De(e.time)} · ${e.client_name?`${e.client_name} (${e.client})`:e.client} · ${e.tool}</small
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
    </tr>`}};customElements.define("airlock-changes",ne);var D=p`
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
`;function E(s){let e=s.effect==="allow"||s.effect==="ask"||s.effect==="deny",t=s.rules??[];return o`${s.effect?o`<span class="chip ${e?s.effect:""}">${s.effect}</span>`:n}${s.no_match?o`<span class="marker">no rule</span>`:n}${s.raised?o`<span class="marker">raised</span>`:n}
    ${s.stop?o`<span class="rules">stop: ${s.stop}</span>`:t.length>0?o`<span class="rules">${t.join(", ")}</span>`:n}`}var le=class extends u{static properties={clients:{state:!0},client:{state:!0},area:{state:!0},domain:{state:!0},inForce:{state:!0},explain:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.client="",this.area="",this.domain="",this.inForce=void 0,this.explain=void 0,this.error="",this.loading=!1}static styles=[D,p`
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
  `];connectedCallback(){super.connectedCallback(),this.loadClients()}fail(e){this.error=e instanceof Error?e.message:String(e),this.inForce=void 0,this.explain=void 0}async loadClients(){let e=++this.request;try{let t=await I();if(e!==this.request)return;this.clients=t.clients??[],this.error="";let r=this.clients[0];r!==void 0&&(this.client=r.id,await this.loadInForce())}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}async loadInForce(){let e=++this.request;if(this.inForce=void 0,this.explain=void 0,this.client!==""){this.loading=!0;try{let t=await Me(this.client,this.area.trim(),this.domain.trim());if(e!==this.request)return;this.inForce=t,this.error=""}catch(t){e===this.request&&this.fail(t)}finally{e===this.request&&(this.loading=!1)}}}async loadExplain(e){let t=++this.request,r=this.client;this.explain=void 0;try{let i=await Ne(e,r);if(t!==this.request)return;this.explain=i,this.error=""}catch(i){t===this.request&&this.fail(i)}}onClient(e){this.client=e.target.value,this.loadInForce()}onSubmit(e){e.preventDefault();let t=new FormData(e.target);this.area=String(t.get("area")??""),this.domain=String(t.get("domain")??""),this.loadInForce()}render(){return this.clients===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:n:this.clients.length===0?o`<p>No MCP client is approved yet, so no rules apply to one.</p>`:o`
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
                  ${j.map(i=>o`<th>${i}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${t.map(i=>this.renderRow(i,i.entity_id===r))}
              </tbody>
            </table>
          </div>`}
    `}renderRow(e,t){return o`<tr class=${t?"selected":""} @click=${()=>{this.loadExplain(e.entity_id)}}>
      <td><button class="entity" type="button">${e.entity_id}</button></td>
      <td>${e.area||o`<span class="absent">—</span>`}</td>
      ${j.map(i=>{let a=e.classes[i];return o`<td>
          ${a?E(a):o`<span class="absent">—</span>`}
        </td>`})}
    </tr>`}renderExplain(e){let t=e.target,r=i=>(i??[]).length>0?(i??[]).join(", "):"—";return o`<section class="explain">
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
      ${j.map(i=>{let a=e.row.classes[i];if(a===void 0)return n;let l=e.matches[i]??[];return o`<h4>${i}: ${E(a)}</h4>
          ${l.length===0?o`<p class="absent">No rule matches.</p>`:o`<ul>
                ${l.map(h=>o`<li><code>${h.rule}</code>: ${h.effect}</li>`)}
              </ul>`}`})}
    </section>`}};customElements.define("airlock-in-force",le);var Fe={string:"",number:0,integer:0,boolean:!1,array:[],object:{}};function ut(s){let e={};if(typeof s=="object"&&s!==null){let t=s,r=Array.isArray(t.required)?t.required.filter(i=>typeof i=="string"):[];for(let i of r){let a=t.properties?.[i]?.type;e[i]=typeof a=="string"&&a in Fe?Fe[a]:null}}return JSON.stringify(e,null,2)}var de=class extends u{static properties={clients:{state:!0},tools:{state:!0},client:{state:!0},tool:{state:!0},args:{state:!0},answer:{state:!0},error:{state:!0},loading:{state:!0}};request=0;constructor(){super(),this.clients=void 0,this.tools=void 0,this.client="",this.tool="",this.args="{}",this.answer=void 0,this.error="",this.loading=!1}static styles=[D,p`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}fail(e){this.error=e instanceof Error?e.message:String(e),this.answer=void 0}async load(){let e=++this.request;try{let[t,r]=await Promise.all([I(),ze()]);if(e!==this.request)return;this.clients=t.clients??[],this.tools=r.tools??[],this.client=this.clients[0]?.id??"";let i=this.tools[0];i!==void 0&&this.selectTool(i),this.error=""}catch(t){e===this.request&&(this.clients=void 0,this.fail(t))}}selectTool(e){this.tool=e.name,this.args=ut(e.input_schema),this.answer=void 0}onClient(e){this.client=e.target.value,this.answer=void 0}onTool(e){let t=e.target.value,r=this.tools?.find(i=>i.name===t);r!==void 0&&this.selectTool(r)}onArgs(e){this.args=e.target.value}async onSubmit(e){e.preventDefault();let t=++this.request;this.answer=void 0;let r;try{r=JSON.parse(this.args)}catch{this.error="The arguments are not JSON.";return}this.loading=!0;try{let i=await Le(this.client,this.tool,r);if(t!==this.request)return;this.answer=i,this.error=""}catch(i){t===this.request&&this.fail(i)}finally{t===this.request&&(this.loading=!1)}}render(){return this.clients===void 0||this.tools===void 0?this.error?o`<div class="alert" role="alert">${this.error}</div>`:n:this.clients.length===0?o`<p>No MCP client is approved yet, so no call can be foreseen.</p>`:o`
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
    </dl>`}};customElements.define("airlock-what-if",de);var We=p`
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
`,Be=p`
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
`;var ce=class extends u{static properties={status:{state:!0},error:{state:!0}};constructor(){super(),this.status=void 0,this.error=""}static styles=[We,p`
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
    `];connectedCallback(){super.connectedCallback(),this.load()}async load(){try{this.status=await Re(),this.error=""}catch(e){this.error=e instanceof Error?e.message:String(e)}}render(){return o`<main>
      ${this.error?o`<div class="alert" role="alert">${this.error}</div>`:null}
      ${this.status?this.renderStatus(this.status):null}
      <airlock-card header="Waiting for your approval"><airlock-approvals></airlock-approvals></airlock-card>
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
    </airlock-card>`}};customElements.define("airlock-app",ce);var Ve=Be.styleSheet;Ve&&(document.adoptedStyleSheets=[...document.adoptedStyleSheets,Ve]);document.body.append(document.createElement("airlock-app"));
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
