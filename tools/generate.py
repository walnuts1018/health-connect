import json,re,hashlib
from pathlib import Path
def snake(k):return re.sub('([a-z0-9])([A-Z])',r'\1_\2',k).lower()
def short(k):return k if len(k)<63 else k[:52]+'_'+hashlib.sha256(k.encode()).hexdigest()[:9]
def cap(k):return k[0].upper()+k[1:]
sql=['-- +goose Up']
go=['package google','import ("encoding/json";"bytes";"errors";"github.com/shopspring/decimal")']
mapping=[]
catalog=[]
cases=[]
def project(table,node,path,depth=0,parent=None):
    pos=len(sql)
    cols=[]; vals=[];fields=[];children=[]
    keys=['record_id']+['ord'+str(i) for i in range(depth)]
    def walk(n,p):
        if '$ref' in n:n=s[n['$ref']]
        if 'properties' in n:
            f=[]
            for k,b in sorted(n['properties'].items()):
                f.append(cap(k)+' '+walk(b,p+[k])+' `json:"'+k+'"`')
            return 'struct{'+ ';'.join(f)+'}'
        key=short(snake('_'.join(p)) or 'value')
        expr='x'+str(depth)+'.v'
        if n.get('type')=='array':
            child=short(table+'_'+key)
            typ,q=project(child,n['items'],path+p+['*'],depth+1,table)
            children.append((expr+" #> '{"+','.join(p)+"}'",q))
            return '[]'+typ
        fmt=n.get('format',n.get('type'))
        db,typ={'int64':('bigint','json.Number'),'int32':('integer','int32'),'double':('numeric','decimal.Decimal'),'boolean':('boolean','bool'),'byte':('bytea','[]byte'),'google-datetime':('timestamptz','string'),'google-duration':('numeric','string')}.get(fmt,('text','string'))
        v="("+expr+" #>> '{"+','.join(p)+"}')"
        if fmt=='byte':v="decode("+v+",'base64')"
        if fmt=='google-duration':v="trim(trailing 's' from "+v+")::numeric*1000000000";key=short(key+'_ns')
        if fmt=='google-datetime':
            frac="rpad(substring("+v+" from '[.]([0-9]+)'),9,'0')"
            cols.append((key+'_ns','smallint'));vals.append("CASE WHEN "+v+" IS NOT NULL THEN coalesce(right("+frac+",3)::integer,0) END")
            v="regexp_replace("+v+",'([.][0-9]{6})[0-9]+','\\1')"
        factor={'weightGrams':'kilograms','heightMillimeters':'meters','millimeters':'meters'}.get(p[0] if len(p)==1 else '')
        if factor:key=factor;v+='::numeric/1000';db='numeric'
        cols.append((key,db));vals.append('('+v+')::'+db)
        mapping.append(dict(pointer='/'+ '/'.join(path+p),table=table,column=key,type=db,source=fmt,conversion='divide by 1000' if factor else fmt,missing='NULL'))
        return '*'+typ
    typ=walk(node,[])
    defs=[k+' bigint NOT NULL' for k in keys]+['"'+k+'" '+t for k,t in cols]+['PRIMARY KEY ('+','.join(keys)+')']
    if parent:defs+=['FOREIGN KEY ('+','.join(keys[:-1])+') REFERENCES health.'+parent+' ON DELETE CASCADE']
    else:defs+=["kind text DEFAULT '"+table+"' NOT NULL CHECK(kind='"+table+"')","FOREIGN KEY(record_id,kind) REFERENCES health.records(id,kind) ON DELETE CASCADE"]
    sql.insert(pos,'CREATE TABLE health.'+table+' ('+', '.join(defs)+');')
    names=keys+['"'+k+'"' for k,t in cols]
    args=['$1']+['x%d.i-1'%i for i in range(1,depth+1)]+vals
    queries=[('INSERT INTO health.'+table+' ('+','.join(names)+') SELECT '+','.join(args),'')]
    for expr,qs in children:
        for q,j in qs:queries.append((q," CROSS JOIN LATERAL jsonb_array_elements(nullif("+expr+",'null'::jsonb)) WITH ORDINALITY x%d(v,i)"%(depth+1)+j))
    safe=['t."'+k+'"' for k,t in cols if t in ('numeric','bigint','integer','boolean') and not re.search('latitude|longitude|birthday|birth_date',k)]
    sql.append("CREATE VIEW analytics."+table+" AS SELECT coalesce(r.start_at,r.observed_date::timestamp AT TIME ZONE 'Asia/Tokyo',r.civil_start_at AT TIME ZONE 'Asia/Tokyo') AS time,a.provider,s.representation,r.id AS record_id"+''.join(',t.'+k for k in keys[1:])+''.join(','+x for x in safe)+" FROM health."+table+" t JOIN health.records r ON r.id=t.record_id JOIN ingest.records i ON i.id=r.id JOIN ops.streams s ON s.id=i.stream_id JOIN health.provider_accounts a ON a.id=s.provider_account_id WHERE i.absent_since IS NULL;")
    return typ,queries
def add(table,field,node):
    typ,qs=project(table,node,[field])
    name=''.join(map(cap,table.split('_')))
    go.append('type '+name+' '+typ)
    cases.append('case "'+table+'":target=new('+name+');queries=[]string{'+','.join('`'+q+' FROM (SELECT $2::jsonb AS v) x0'+j+'`' for q,j in qs)+'}')
for version in ['v4','v4beta']:
    s=json.load(open('schema/google-health/'+version+'.json'))['schemas']
    for k,shape,ops,scope,table in json.load(open('schema/catalog.json')):
        if ('beta' in k)!=(version=='v4beta'):continue
        k=k.split()[0];field=re.sub('-([a-z])',lambda m:m[1].upper(),k)
        if 'L' in ops or 'R' in ops:add(table,field,s['DataPoint']['properties'][field])
        agg=''
        if 'A' in ops:
            agg=table+('_aggregates' if 'L' in ops or 'R' in ops else '')
            add(agg,field,s['RollupDataPoint']['properties'][field])
        catalog.append([k,field,shape,ops,version,table,agg])
    if version=='v4':
        for f in ['Profile','Identity','Settings','PairedDevice','IrnProfile','DataSource']:add('google_'+snake(f),f,{'$ref':f})
        personal_ranges=[
            ('heart-rate-variability-personal-range','heartRateVariabilityPersonalRange','heart_rate_variability_personal_ranges'),
            ('resting-heart-rate-personal-range','restingHeartRatePersonalRange','resting_heart_rate_personal_ranges'),
        ]
        for identifier,field,table in personal_ranges:
            add(table,field,s['DailyRollupDataPoint']['properties'][field])
            catalog.append([identifier,field,'D','C','v4','',table])

go.append('var Catalog=[]Entry{'+','.join('{'+','.join(map(json.dumps,row))+'}' for row in catalog)+'}')
go.append('func Projection(table string,raw json.RawMessage)([]string,error){var target any;var queries []string; switch table {'+';'.join(cases)+';default:return nil,errors.New("unknown kind")};d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();return queries,d.Decode(target)}')
Path('provider/google/schema.go').write_text('\n'.join(go))
Path('migrations/00002_types.sql').write_text('\n'.join(sql)+'\n')
Path('schema/mapping.json').write_text(json.dumps(mapping,indent=2))
