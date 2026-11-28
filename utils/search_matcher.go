package utils

import "github.com/a-h/templ"

// SearchMatcherJS is the ONE client-side search matcher of the library
// (ADR-0051): every piece of markup that filters or ranks by free text in the
// browser scores with this rule — SearchBox over rendered rows or a static
// index, CommandPalette, Combobox. The scoring rule mirrors search.Score of
// go-cqrs-lite `search/v4` exactly (every term must match; a field equal to
// the term scores 3× its weight, a term that starts a word of the field 2×,
// a substring 1×; the document score is the sum of the per-term best field
// scores; order is score descending, ties by id ascending). A conformance
// corpus both runtimes replay pins the two together
// (TestSearchConformanceCorpus).
//
// The module is a singleton on window.tcSearch, guarded so several emitters
// on one page define it once. It is CSP-safe: no eval, no new Function, no
// innerHTML — rendered results are built from createElement and textContent.
//
// The scoring half (terms, fold, fieldScore, score, rank, matches) is pure.
// The behaviour half listens on document for inputs carrying data-tc-search:
//
//	data-tc-search-rows="<selector>"  container whose [data-tc-search-item]
//	                                  rows are hidden when they do not match;
//	                                  the first [data-tc-search-count] inside
//	                                  it (or the aria-controls region) gets
//	                                  the number of visible rows
//	data-tc-search-index="<url>"      a static index, fetched once and cached:
//	{fields:[{name,weight}], docs:[{id, url, fields:{name:text}}}]} rendered
//	                                  into the aria-controls region
//	data-tc-search-debounce="<ms>"    delay after the last keystroke
//	data-tc-search-limit="<n>"        most results rendered from an index
//
// A response that arrives after a newer request started is discarded (a
// sequence number plus AbortController), so a slow first response can never
// overwrite the second. Enter runs the match at once but never during an IME
// composition (isComposing or keyCode 229); Escape clears the field.
//
// Highlighting uses the CSS Custom Highlight API (range name "tc-search")
// when window.CSS.highlights exists and falls back to <mark> elements built
// from text nodes otherwise.
//
// Render it through SearchMatcherScript; never inline it by hand.
const SearchMatcherJS = searchMatcherCoreJS + searchMatcherDriverJS

// SearchMatcherScript renders the client matcher through ScriptComponent
// (nonce'd, omit-empty). Every component that relies on window.tcSearch
// emits it before its visible output.
func SearchMatcherScript(nonce string) templ.Component {
	return ScriptComponent(nonce, SearchMatcherJS, "search matcher script")
}

// searchMatcherCoreJS is the pure scoring rule. Fold lower-cases per
// character so an index in the folded text is an index in the original.
const searchMatcherCoreJS = "if(!window.tcSearch){window.tcSearch=(function(){" +
	"'use strict';" +
	"var ALNUM=/[\\p{L}\\p{Nd}]/u;" +
	"function isSpace(c){return c===32||(c>=9&&c<=13)||c===133||c===160||c===5760||(c>=8192&&c<=8202)||c===8232||c===8233||c===8239||c===8287||c===12288;}" +
	"function fold(text){var s=String(text==null?'':text),out='',i,low;for(i=0;i<s.length;i++){low=s.charAt(i).toLowerCase();out+=low.length===1?low:s.charAt(i);}return out;}" +
	"function terms(query){var words=[],current='',quoted=false,active=false,s=String(query==null?'':query),i,c;" +
	"for(i=0;i<s.length;i++){c=s.charCodeAt(i);" +
	"if(c===34){quoted=!quoted;active=true;}" +
	"else if(!quoted&&isSpace(c)){if(active){words.push(current);}current='';active=false;}" +
	"else{current+=s.charAt(i);active=true;}}" +
	"if(active){words.push(current);}return words;}" +
	"function wordPrefix(field,term){var from=0,idx,at,head,prev;for(;;){idx=field.indexOf(term,from);if(idx<0){return false;}at=idx;if(at===0){return true;}" +
	"head=field.slice(0,at);prev=head.charAt(head.length-1);if(head.charCodeAt(head.length-1)>=0xDC00&&head.charCodeAt(head.length-1)<=0xDFFF){prev=head.slice(-2);}" +
	"if(!ALNUM.test(prev)){return true;}from=at+term.length;}}" +
	"function fieldScore(field,term){if(field===''){return 0;}if(field===term){return 3;}if(wordPrefix(field,term)){return 2;}return field.indexOf(term)!==-1?1:0;}" +
	"function score(query,fields,doc){var ts=terms(query),i,j;if(!ts.length){return 0;}" +
	"var values=fields.map(function(f){var v=doc.fields&&doc.fields[f.name];return fold(v==null?'':v);});var total=0;" +
	"for(i=0;i<ts.length;i++){var ft=fold(ts[i]),best=0;for(j=0;j<fields.length;j++){var w=fields[j].weight||1;var s=fieldScore(values[j],ft)*w;if(s>best){best=s;}}" +
	"if(best===0){return 0;}total+=best;}return total;}" +
	"function rank(query,fields,docs){var out=[],i;for(i=0;i<docs.length;i++){out.push({id:docs[i].id,score:score(query,fields,docs[i]),doc:docs[i]});}" +
	"if(!terms(query).length){return out;}" +
	"return out.filter(function(h){return h.score>0;}).sort(function(a,b){if(b.score!==a.score){return b.score-a.score;}return a.id<b.id?-1:(a.id>b.id?1:0);});}" +
	"function matches(query,texts){var ts=terms(query);if(!ts.length){return true;}var folded=texts.map(function(t){return fold(t);});" +
	"return ts.every(function(t){var ft=fold(t);return folded.some(function(f){return fieldScore(f,ft)>0;});});}" +
	"function markRanges(root,query){var ranges=[],ts=terms(query),walker,n,text,folded,k,idx;" +
	"if(!ts.length){return ranges;}" +
	"walker=document.createTreeWalker(root,NodeFilter.SHOW_TEXT);" +
	"while((n=walker.nextNode())){" +
	"if(!n.nodeValue||/^(SCRIPT|STYLE|MARK|TEMPLATE)$/i.test(n.parentNode.nodeName)){continue;}" +
	"text=n.nodeValue;folded=fold(text);" +
	"for(k=0;k<ts.length;k++){idx=folded.indexOf(fold(ts[k]));while(idx!==-1){ranges.push({node:n,start:idx,end:idx+ts[k].length});idx=folded.indexOf(fold(ts[k]),idx+1);}}}" +
	"return ranges;}" +
	"function unwrapMarks(root){var marks=root.querySelectorAll('mark'),i;for(i=0;i<marks.length;i++){var m=marks[i],p=m.parentNode;if(!p){continue;}p.replaceChild(m.firstChild||document.createTextNode(''),m);}root.normalize();}" +
	"function highlight(root,query){var ranges,useAPI=!!(window.CSS&&CSS.highlights&&typeof Highlight==='function'),i,r;" +
	"if(!useAPI){unwrapMarks(root);}" +
	"ranges=markRanges(root,query).sort(function(a,b){return a.node===b.node?b.start-a.start:0;});" +
	"if(!ranges.length){if(useAPI){CSS.highlights.delete('tc-search');}return;}" +
	"if(useAPI){var h=new (Highlight)(document.createRange());for(i=0;i<ranges.length;i++){r=document.createRange();r.setStart(ranges[i].node,ranges[i].start);r.setEnd(ranges[i].node,ranges[i].end);h.add(r);}CSS.highlights.set('tc-search',h);return;}" +
	"for(i=0;i<ranges.length;i++){var node=ranges[i].node;if(!node.nodeValue||ranges[i].end>node.nodeValue.length){continue;}var tail=node.splitText(ranges[i].start);tail.splitText(ranges[i].end-ranges[i].start);" +
	"var mark=document.createElement('mark');node.parentNode.insertBefore(mark,tail);mark.appendChild(tail);}}" +
	"return {fold:fold,terms:terms,fieldScore:fieldScore,score:score,rank:rank,matches:matches,highlight:highlight};})()}"

// searchMatcherDriverJS is the behaviour half over [data-tc-search] inputs.
const searchMatcherDriverJS = "(function(){" +
	"'use strict';" +
	"if(!window.tcSearch||window.tcSearchDriverAttached){return;}window.tcSearchDriverAttached=true;" +
	"var S=window.tcSearch,seq=0,timer=null,controller=null,cache={}," +
	"limitOf=function(input){var n=parseInt(input.getAttribute('data-tc-search-limit'),10);return isNaN(n)||n<1?20:n;}," +
	"delayOf=function(input){var n=parseInt(input.getAttribute('data-tc-search-debounce'),10);return isNaN(n)?300:Math.max(0,n);}," +
	"regionOf=function(input){var id=input.getAttribute('aria-controls');var el=id?document.getElementById(id):null;return el||input.closest('[data-tc-search-box]')||document;};" +
	"function textFieldsOf(row){var named=row.querySelectorAll('[data-tc-search-field]'),texts=[],i;if(!named.length){return [row.textContent];}" +
	"for(i=0;i<named.length;i++){texts.push(named[i].textContent);}return texts;}" +
	"function setCount(scope,count){var el=scope.querySelector('[data-tc-search-count]');if(!el){return;}el.setAttribute('data-tc-search-count-value',String(count));" +
	"var slot=el.querySelector('[data-tc-search-count-value]');if(slot){slot.textContent=String(count);}else{el.textContent=String(count);}}" +
	"function filterRows(input){var selector=input.getAttribute('data-tc-search-rows');var container=selector?document.querySelector(selector):null;if(!container){return;}" +
	"var rows=container.querySelectorAll('[data-tc-search-item]'),visible=0,i;for(i=0;i<rows.length;i++){var hit=S.matches(input.value,textFieldsOf(rows[i]));rows[i].hidden=!hit;if(hit){visible++;}}" +
	"container.setAttribute('data-tc-search-empty',visible===0&&rows.length>0?'true':'false');setCount(container,visible);}" +
	"function loadIndex(url){if(cache[url]){return cache[url];}" +
	"cache[url]=fetch(url,{credentials:'same-origin'}).then(function(res){if(!res.ok){throw new Error('search index '+res.status);}" +
	"return res.json();}).then(function(ix){var fields=(ix&&ix.fields||[]).map(function(f){return {name:String(f.name),weight:Number(f.weight)||0};});" +
	"if(!fields.length){throw new Error('search index has no fields');}return {fields:fields,docs:(ix&&ix.docs)||[]};}," +
	"function(err){delete cache[url];throw err;});return cache[url];}" +
	"function fill(node,doc){var slots=node.querySelectorAll('[data-tc-search-field]'),links=node.querySelectorAll('[data-tc-search-href]'),i;" +
	"for(i=0;i<slots.length;i++){var key=slots[i].getAttribute('data-tc-search-field');slots[i].textContent=doc.fields&&doc.fields[key]!=null?String(doc.fields[key]):'';}" +
	"for(i=0;i<links.length;i++){var href=links[i].getAttribute('data-tc-search-href');links[i].setAttribute('href',href&&href!=='true'?String(doc.fields[href]||''):String(doc.url||''));}}" +
	"function defaultValue(doc,fields,names){var i,j;for(j=0;j<names.length;j++){for(i=0;i<fields.length;i++){if(fields[i].name===names[j]&&doc.fields&&doc.fields[names[j]]){return String(doc.fields[names[j]]);}}}return '';}" +
	"function buildDefault(doc,fields){var li=document.createElement('li'),a=document.createElement('a'),title=document.createElement('span'),body=defaultValue(doc,fields,['body','description','text']);" +
	"a.setAttribute('href',String(doc.url||''));title.setAttribute('data-tc-search-highlight','');title.setAttribute('data-tc-search-field','title');" +
	"title.textContent=defaultValue(doc,fields,['title','name','label'])||String(doc.id||'');a.appendChild(title);li.appendChild(a);" +
	"if(body){var p=document.createElement('p');p.setAttribute('data-tc-search-highlight','');p.setAttribute('data-tc-search-field','body');p.textContent=body;li.appendChild(p);}return li;}" +
	"function buildFromTemplate(template,doc){var node=template.content.firstElementChild.cloneNode(true);fill(node,doc);return node;}" +
	"function renderIndex(input){var target=regionOf(input),url=input.getAttribute('data-tc-search-index');if(!url||!target.replaceChildren){return;}" +
	"var my=++seq;if(controller){controller.abort();}controller=typeof AbortController==='function'?new AbortController():null;" +
	"loadIndex(url).then(function(ix){if(my!==seq){return;}" +
	"var template=target.querySelector('template[data-tc-search-template]')||document.getElementById(target.id+'-template');" +
	"var hits=S.rank(input.value,ix.fields,ix.docs),top=hits.slice(0,limitOf(input)),list=document.createElement('ul'),old=target.querySelectorAll('[data-tc-search-list]'),i;" +
	"list.setAttribute('data-tc-search-list','');for(i=0;i<top.length;i++){list.appendChild(template?buildFromTemplate(template,top[i].doc):buildDefault(top[i].doc,ix.fields));}" +
	"for(i=0;i<old.length;i++){old[i].remove();}target.appendChild(list);" +
	"target.setAttribute('data-tc-search-empty',top.length===0?'true':'false');setCount(target,top.length);" +
	"var marked=target.querySelectorAll('[data-tc-search-highlight]');for(i=0;i<marked.length;i++){S.highlight(marked[i],input.value);}}," +
	"function(err){if(my!==seq){return;}target.setAttribute('data-tc-search-error','true');});}" +
	"function run(input){if(input.getAttribute('data-tc-search-rows')){filterRows(input);}if(input.getAttribute('data-tc-search-index')){renderIndex(input);}}" +
	"function schedule(input){if(timer){clearTimeout(timer);timer=null;}var wait=delayOf(input);if(!wait){run(input);return;}timer=setTimeout(function(){timer=null;run(input);},wait);}" +
	"document.addEventListener('input',function(e){var input=e.target.closest?e.target.closest('[data-tc-search]'):null;if(!input){return;}schedule(input);});" +
	"document.addEventListener('keydown',function(e){" +
	"var input=e.target.closest?e.target.closest('[data-tc-search]'):null;if(!input){return;}" +
	"if(e.isComposing||e.keyCode===229){return;}" +
	"if(e.key==='Enter'){if(timer){clearTimeout(timer);timer=null;}run(input);return;}" +
	"if(e.key==='Escape'&&input.value){input.value='';run(input);input.dispatchEvent(new Event('input',{bubbles:true}));e.preventDefault();}});" +
	"document.addEventListener('click',function(e){var button=e.target.closest?e.target.closest('[data-tc-search-clear]'):null;if(!button){return;}" +
	"var region=button.closest('[data-tc-search-results]'),box=button.closest('[data-tc-search-box]'),id=region?region.id:'';" +
	"var input=id?document.querySelector('[aria-controls=\"'+id+'\"]'):null;input=input||((box||document).querySelector('[data-tc-search]'));" +
	"if(!input){return;}e.preventDefault();if(timer){clearTimeout(timer);timer=null;}input.value='';run(input);input.focus();" +
	"input.dispatchEvent(new Event('input',{bubbles:true}));});" +
	"})();\n"
