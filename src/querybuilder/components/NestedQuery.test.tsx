import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import React from 'react';

import { PrometheusDatasource } from '../../datasource';
import { PromVisualQueryBinary } from '../types';

import { NestedQuery } from './NestedQuery';

jest.mock('./PromQueryBuilder', () => ({ PromQueryBuilder: () => null }));

describe('NestedQuery', () => {
  const renderNestedQuery = (vectorMatches: string) => {
    const onChange = jest.fn();
    const props = {
      datasource: {} as PrometheusDatasource,
      index: 0,
      onChange,
      onRemove: jest.fn(),
      onRunQuery: jest.fn(),
      showExplain: false,
    };
    const nestedQuery = (vectorMatches: string): PromVisualQueryBinary => ({
      operator: '/',
      vectorMatches,
      vectorMatchesType: 'on',
      query: { metric: 'up', labels: [], operations: [] },
    });
    const { rerender } = render(<NestedQuery nestedQuery={nestedQuery(vectorMatches)} {...props} />);
    return {
      onChange,
      rerender: (vectorMatches: string) => rerender(<NestedQuery nestedQuery={nestedQuery(vectorMatches)} {...props} />),
    };
  };

  it('shows Vector matches of the previous query after the browser Back button', async () => {
    const { onChange, rerender } = renderNestedQuery('instance');
    const vectorMatches = screen.getByDisplayValue('instance');

    await userEvent.clear(vectorMatches);
    await userEvent.type(vectorMatches, 'job{Enter}');
    expect(onChange).toHaveBeenLastCalledWith(0, expect.objectContaining({ vectorMatches: 'job' }));
    rerender('job');

    rerender('instance');
    expect(vectorMatches).toHaveValue('instance');
  });
});
