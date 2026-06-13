import { ChangeDetectionStrategy, Component } from '@angular/core';
import { EntityCrudComponent } from '../../shared/entity-crud.component';
import { SUPPLIER_CONFIG } from '../entity-configs';

@Component({
  selector: 'app-supplier-list',
  imports: [EntityCrudComponent],
  template: '<app-entity-crud [config]="config" />',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SupplierListComponent {
  protected readonly config = SUPPLIER_CONFIG;
}
