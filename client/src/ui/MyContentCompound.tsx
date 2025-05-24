import React, {useState, useEffect} from "react";
import { ContentCompound } from "../types/content";
import MyContentMolecule from "./MyContentMolecule";
import { getOrganisationConfig } from "../config/compoundConfigs";

interface MyContentCompoundProps {
    index: number; 
    maxCompounds: number;
    compound: ContentCompound;
    searchEmb: number[]
}

function MyContentCompound(props: MyContentCompoundProps) {
    const {index, maxCompounds, compound, searchEmb} = props;

    let initialHiddenMoleculesArr: boolean[] = []
    for (let i = 0; i < compound.molecules.length; i++) {
        initialHiddenMoleculesArr.push(false);
    }

    const [isCompoundHidden, setIsCompoundHidden] = useState(false);
    const [hiddenMoleculesArr, setHiddenMoleculesArr] = useState(initialHiddenMoleculesArr);

    useEffect(() => {
        setIsCompoundHidden(hiddenMoleculesArr.every(value => value === true));
    }, [hiddenMoleculesArr]);

    const extraListItemCss = index === (maxCompounds-1) ? "" : "mb-8";
    const stubbedTimeline = (index === maxCompounds-1)
        ? <div className="absolute w-3 h-1 bg-gray-500 rounded-full -start-1.5 border border-stone-50"/>
        : <></> 

    let subheadingHTML;
    if (!compound.subheading.link) {
        subheadingHTML = <time className="text-xs md:text-sm font-normal leading-none text-gray-500">
            {compound?.subheading?.text}
        </time>;
    } else {
        subheadingHTML = <a
            href={ compound?.subheading?.link }
            target="_blank"
            rel="noopener noreferrer"
        >
                { compound?.subheading?.text }
        </a>;
    }

    return (
        <li hidden={isCompoundHidden} className={"ms-4 " + extraListItemCss}>
            <div className={`absolute w-3 h-3 ${getOrganisationConfig(compound.heading.text).bgColour} rounded-full -start-1.5 border border-stone-50`}/>
            <div className="flex flex-col gap-y-4">
                <div className="flex flex-col">
                    <span className="block text-sm md:text-base font-semibold">{ compound?.heading.text }</span>    
                    {subheadingHTML}
                </div>
                {compound?.molecules?.map((molecule, index) => <MyContentMolecule key={index} {...{index, molecule, searchEmb, setHiddenMoleculesArr}}/>)}
            </div>
            {stubbedTimeline}
        </li>
    );
}

export default MyContentCompound;