# No grant, signer or update handler ever serves a caller that is not the operator.
import Base
import ./Operator.bend as Operator
import ./OperatorFacts.bend as Facts

law operator_handlers_cover_domain:
  {Operator.operator_inputs(Facts.operator_rows()) == Operator.operator_domain() : List<String>}

law only_the_operator_is_served:
  {Operator.operator_disagreements(Facts.operator_rows()) == [] : List<String>}
