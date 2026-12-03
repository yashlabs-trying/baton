import json, os, time
from decimal import Decimal

class Budget:
    """Shared conservative INR controller. Sequential dispatch only."""
    def __init__(self, path, cap_inr=60.0, reserve_inr=10.0):
        self.path=path; self.cap=Decimal(str(cap_inr)); self.reserve_inr=Decimal(str(reserve_inr))
        self.ledger=[]; self._load()
    def _load(self):
        if os.path.exists(self.path):
            for line in open(self.path, encoding="utf-8"):
                if line.strip(): self.ledger.append(json.loads(line))
    def spent(self):
        return sum(Decimal(str(x.get("actual_inr",0) or 0)) for x in self.ledger if x.get("state")=="reconciled")
    def reserved(self):
        return sum(Decimal(str(x.get("reserved_inr",0) or 0)) for x in self.ledger if x.get("state")=="reserved")
    def remaining(self):
        return self.cap - self.spent() - self.reserved()
    def reserve(self, model, in_tokens, max_out, input_rate, output_rate, minimum_inr=0.0, tag=""):
        # 20% safety margin on token components, plus any minimum.
        cost=(Decimal(str(in_tokens))*Decimal(str(input_rate))+Decimal(str(max_out))*Decimal(str(output_rate)))*Decimal("1.20")+Decimal(str(minimum_inr))
        if cost <= 0: cost=Decimal("0.01")
        if self.spent()+self.reserved()+cost > self.cap:
            raise RuntimeError(f"budget cap would be exceeded: need {cost} remaining {self.remaining()}")
        rec={"id":f"r{len(self.ledger)+1:05d}","model":model,"tag":tag,"in_est":in_tokens,"max_out":max_out,
             "input_rate":float(input_rate),"output_rate":float(output_rate),"reserved_inr":float(cost),
             "actual_inr":0.0,"state":"reserved","ts":time.time()}
        self.ledger.append(rec); self._write(rec); return rec
    def reconcile(self, rec, prompt_tokens, completion_tokens, actual_inr=None):
        cost = Decimal(str(actual_inr)) if actual_inr is not None else Decimal(str(prompt_tokens))*Decimal(str(rec["input_rate"]))+Decimal(str(completion_tokens))*Decimal(str(rec["output_rate"]))
        rec["actual_inr"]=float(cost); rec["prompt_tokens"]=prompt_tokens; rec["completion_tokens"]=completion_tokens; rec["state"]="reconciled"
        self._write(rec)
    def release(self, rec, reason):
        rec["state"]="released"; rec["reason"]=reason; self._write(rec)
    def _write(self, rec):
        os.makedirs(os.path.dirname(self.path),exist_ok=True)
        with open(self.path,"a",encoding="utf-8") as f: f.write(json.dumps(rec)+"\n")
    def summary(self):
        return {"cap_inr":float(self.cap),"reserved_inr":float(self.reserved()),"spent_inr":float(self.spent()),"remaining_inr":float(self.remaining()),"entries":len(self.ledger)}


